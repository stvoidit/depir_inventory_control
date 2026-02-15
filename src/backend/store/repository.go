package store

import (
	"context"
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

func (db *DB) updateLastAction(ctx context.Context, tx pgx.Tx, requestID uint64) (err error) {
	_, err = tx.Exec(ctx, "UPDATE depir_inventory_control.requests SET last_action=now() WHERE id = $1::int", requestID)
	return
}

// SelectItemsRequests - выборка всех заявок
func (db *DB) SelectItemsRequests(ctx context.Context, forUserID uint64, cutomersID ...uint64) ([]ItemsRequest, error) {
	const q = `
	SELECT
		id
		, customer
		, null
		, mob_number
		, office_number
		, status
		, executor
		, postponed
		, deposition_reason
		, refused
		, refused_reason
		, customer_comment
		, executor_comment
		, '[]'::jsonb AS warehouse_items
		, journal
		, executor_mob_number
		, issued_comment
		, return_comment
		, jsonb_array_length(warehouse_items) AS bucket_size
		, last_action
	FROM
		depir_inventory_control.requests_view
	WHERE CASE WHEN array_length($1::int[], 1) > 0 THEN (customer ->> 'id')::int = ANY($1::int[]) ELSE TRUE END`
	var data = make([]ItemsRequest, 0)
	rows, err := db.pool.Query(ctx, q, cutomersID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ir ItemsRequest
		if err := ir.Scan(rows); err != nil {
			return nil, err
		}
		// фильтр черновиков - любой юзер видит только свои черновики
		if ir.Status.ID == 1 && ir.Customer.ID != forUserID {
			continue
		}
		data = append(data, ir)
	}
	return data, rows.Err()
}

func (db *DB) GetImageFile(ctx context.Context, ifms string, imageID string) (time.Time, []byte, error) {
	var lm time.Time
	var lastModified time.Time
	if err := db.pool.QueryRow(ctx,
		`SELECT last_modified FROM depir_inventory_control.warehouse_items WHERE file_uuid = $1::uuid LIMIT 1`,
		imageID,
	).Scan(&lastModified); err != nil {
		return lm, nil, err
	}
	if strings.EqualFold(lastModified.Format(time.RFC1123), ifms) {
		return lm, nil, ErrNotModified
	}
	const q = `SELECT last_modified, photo_64 FROM depir_inventory_control.warehouse_items WHERE file_uuid = $1::uuid LIMIT 1`
	var s string
	if err := db.pool.QueryRow(ctx, q, imageID).Scan(&lm, &s); err != nil {
		return lm, nil, err
	}
	parts := strings.SplitN(s, ",", 2)
	if len(parts) < 2 {
		return lm, nil, errImageNotFound
	}
	b, err := base64.StdEncoding.DecodeString(parts[1])
	return lm, b, err
}

// InsertRequest - добавление заказа в БД
func (db *DB) InsertRequest(ctx context.Context, ir *ItemsRequest, userID uint64) (uint64, error) {
	if err := ir.Vlidate(); err != nil {
		return 0, err
	}
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var creatorID *uint64
	if ir.Customer.ID != 0 {
		creatorID = new(uint64)
		*creatorID = userID
		userID = ir.Customer.ID
	}
	const insertRequest = `
	INSERT INTO depir_inventory_control.requests
	(
		customer_id,
		mob_number,
		office_number,
		status_id,
		postponed,
		deposition_reason,
		refused,
		refused_reason,
		customer_comment,
		executor_comment,
		executor_mob_number,
		issued_comment,
		return_comment,
		creator_id
	)
	VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
	RETURNING id`
	if err := tx.QueryRow(ctx, insertRequest,
		userID,
		ir.MobNumber,
		ir.OfficeNumber,
		ir.Status.ID,
		ir.Postponed,
		ir.DepositionReason,
		ir.Refused,
		ir.RefusedReason,
		ir.CustomerComment,
		ir.ExecutorComment,
		ir.ExcutorMobNumber,
		ir.IssuedComment,
		ir.ReturnComment,
		creatorID).Scan(&ir.ID); err != nil {
		return 0, err
	}
	const insertRequestItem = `
	INSERT INTO depir_inventory_control.requests_items
	(request_id, item_id, quantity, quantity_issued, issued)
	VALUES($1::int, $2::int, $3::int, $3::int, false)
	`
	for i := range ir.WarehouseItems {
		item := ir.WarehouseItems[i]
		if _, err := tx.Exec(ctx,
			insertRequestItem,
			ir.ID,
			item.ID,
			item.Quantity); err != nil {
			return 0, err
		}
	}
	const insertJournal = `INSERT INTO depir_inventory_control.journal (request_id, status_id, user_id) VALUES($1, $2, $3)`
	if _, err := tx.Exec(ctx,
		insertJournal,
		ir.ID,
		ir.Status.ID,
		userID); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return ir.ID, nil
}

// SelectItemsRequest - ...
func (db *DB) SelectItemsRequest(ctx context.Context, id uint64) (ItemsRequest, error) {
	const q = `
	SELECT
		id
		, customer
		, creator
		, mob_number
		, office_number
		, status
		, executor
		, postponed
		, deposition_reason
		, refused
		, refused_reason
		, customer_comment
		, executor_comment
		, warehouse_items
		, journal
		, executor_mob_number
		, issued_comment
		, return_comment
		, jsonb_array_length(warehouse_items) AS bucket_size
		, last_action
	FROM
		depir_inventory_control.select_request($1::int)`
	var ir ItemsRequest
	err := ir.Scan(db.pool.QueryRow(ctx, q, id))
	if err != nil && errors.Is(err, pgx.ErrNoRows) {
		err = errRequestNotFound
	}
	return ir, err
}

// // SaveChangeItemsRequest - сохранить изменения (выдача предметов)
// func (db *DB) SaveChangeItemsRequest(ctx context.Context, ir ItemsRequest) (err error) {
// 	if err := ir.Vlidate(); err != nil {
// 		return err
// 	}
// 	tx, err := db.pool.Begin(ctx)
// 	if err != nil {
// 		return err
// 	}
// 	defer tx.Rollback(ctx)
// 	const existsRI = `SELECT EXISTS(SELECT 1 FROM depir_inventory_control.requests_items ri WHERE ri.request_id = $1::int AND ri.item_id = $2::int)`
// 	const updateWItems = `UPDATE depir_inventory_control.requests_items SET issued=$3::bool WHERE request_id = $1::int AND item_id = $2::int`
// 	const insertRequestItem = `INSERT INTO depir_inventory_control.requests_items (request_id, item_id, quantity, issued) VALUES($1::int, $2::int, $3::int, $4::bool)`
// 	for i := range ir.WarehouseItems {
// 		var exists bool
// 		if err := tx.QueryRow(ctx, existsRI, ir.ID, ir.WarehouseItems[i].ID).Scan(&exists); err != nil {
// 			return err
// 		}
// 		if exists {
// 			if _, err := tx.Exec(ctx, updateWItems, ir.ID, ir.WarehouseItems[i].ID, ir.WarehouseItems[i].Issued); err != nil {
// 				return err
// 			}
// 		} else {
// 			if _, err := tx.Exec(ctx, insertRequestItem, ir.ID, ir.WarehouseItems[i].ID, ir.WarehouseItems[i].Quantity, ir.WarehouseItems[i].Issued); err != nil {
// 				return err
// 			}
// 		}
// 	}
// 	const deleteWItems = `DELETE FROM depir_inventory_control.requests_items WHERE request_id = $1::int and item_id != ALL($2)`
// 	if _, err := tx.Exec(ctx, deleteWItems, ir.ID, ir.WarehouseItemsID()); err != nil {
// 		return err
// 	}
// 	if err := db.updateLastAction(ctx, tx, ir.ID); err != nil {
// 		return err
// 	}
// 	return tx.Commit(ctx)
// }

// ChangeStatus - изменение статуса заявки
func (db *DB) ChangeStatus(ctx context.Context, requestID, statusID uint64, userID uint64) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	const q = `UPDATE depir_inventory_control.requests SET status_id = $2::int4, executor_id = CASE WHEN $2::int4 = 3 AND executor_id IS NULL THEN $3::int4 ELSE executor_id END WHERE id = $1::int4`
	if _, err := tx.Exec(ctx, q, requestID, statusID, userID); err != nil {
		return err
	}
	const insertJournal = `INSERT INTO depir_inventory_control.journal (request_id, status_id, user_id) VALUES($1, $2, $3)`
	if _, err := tx.Exec(ctx, insertJournal, requestID, statusID, userID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return db.updateLastAction(ctx, tx, requestID)
}

// ChangeStatus - изменение статуса заявки
func (db *DB) changeStatus(ctx context.Context, tx pgx.Tx, requestID, statusID uint64, userID uint64) error {
	const q = `UPDATE depir_inventory_control.requests SET status_id = $2::int4, executor_id = CASE WHEN $2::int4 = 3 AND executor_id IS NULL THEN $3::int4 ELSE executor_id END WHERE id = $1::int4`
	if _, err := tx.Exec(ctx, q, requestID, statusID, userID); err != nil {
		return err
	}
	const insertJournal = `INSERT INTO depir_inventory_control.journal (request_id, status_id, user_id) VALUES($1, $2, $3)`
	if _, err := tx.Exec(ctx, insertJournal, requestID, statusID, userID); err != nil {
		return err
	}
	return nil
}

// statusIsChanged - изменился статус
func (db *DB) statusIsChanged(ctx context.Context, requestID, statusID uint64) (hasChange bool) {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		log.Println("ERROR:", err)
		return
	}
	defer tx.Rollback(ctx)
	if err := tx.QueryRow(ctx, `SELECT status_id != $2::int4 FROM depir_inventory_control.requests WHERE id = $1::int4`, requestID, statusID).Scan(&hasChange); err != nil {
		log.Println("ERROR:", err)
		return
	}
	if err := db.updateLastAction(ctx, tx, requestID); err != nil {
		log.Println("ERROR:", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		log.Println("ERROR:", err)
		return
	}
	return
}

// UpdateRequest - ...
func (db *DB) UpdateRequest(ctx context.Context, ir ItemsRequest, userID uint64) error {
	if ir.Status.ID == 2 && ir.Executor != nil {
		ir.Status.ID = 3
	}
	if err := ir.Vlidate(); err != nil {
		return err
	}
	var statusChanged = db.statusIsChanged(ctx, ir.ID, ir.Status.ID)
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	const existsRI = `SELECT EXISTS(SELECT 1 FROM depir_inventory_control.requests_items ri WHERE ri.request_id = $1::int AND ri.item_id = $2::int)`
	const updateWItems = `UPDATE depir_inventory_control.requests_items SET issued=$3::bool, quantity=$4, quantity_issued=$5::int WHERE request_id = $1::int AND item_id = $2::int`
	const insertRequestItem = `INSERT INTO depir_inventory_control.requests_items (request_id, item_id, quantity, quantity_issued, issued) VALUES($1::int, $2::int, $3::int, $3::int, $4::bool)`
	for i := range ir.WarehouseItems {
		var exists bool
		if err := tx.QueryRow(ctx, existsRI, ir.ID, ir.WarehouseItems[i].ID).Scan(&exists); err != nil {
			return err
		}
		if exists {
			if _, err := tx.Exec(ctx, updateWItems,
				ir.ID,
				ir.WarehouseItems[i].ID,
				ir.WarehouseItems[i].Issued,
				ir.WarehouseItems[i].Quantity,
				ir.WarehouseItems[i].QuantityIssued); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, insertRequestItem,
				ir.ID,
				ir.WarehouseItems[i].ID,
				ir.WarehouseItems[i].Quantity,
				ir.WarehouseItems[i].Issued); err != nil {
				return err
			}
		}
	}
	const deleteWItems = `DELETE FROM depir_inventory_control.requests_items WHERE request_id = $1::int and item_id != ALL($2)`
	if _, err := tx.Exec(ctx, deleteWItems, ir.ID, ir.WarehouseItemsID()); err != nil {
		return err
	}
	const q = `
	UPDATE depir_inventory_control.requests
	SET
		postponed=$2,
		deposition_reason=$3,
		refused=$4,
		refused_reason=$5,
		executor_comment=$6,
		mob_number=$7,
		office_number=$8,
		customer_comment=$9,
		executor_id=$10,
		executor_mob_number=$11,
		issued_comment=$12,
		return_comment=$13
	WHERE id = $1::int4`
	if _, err := tx.Exec(ctx, q,
		ir.ID,
		ir.Postponed,
		ir.DepositionReason,
		ir.Refused,
		ir.RefusedReason,
		ir.ExecutorComment,
		ir.MobNumber,
		ir.OfficeNumber,
		ir.CustomerComment,
		ir.ExecutorID(),
		ir.ExcutorMobNumber,
		ir.IssuedComment,
		ir.ReturnComment); err != nil {
		log.Println(err)
		return err
	}
	if statusChanged {
		if err := db.changeStatus(ctx, tx, ir.ID, ir.Status.ID, userID); err != nil {
			log.Println(err)
			return err
		}
	}
	if err := db.updateLastAction(ctx, tx, ir.ID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DeleteRequest - удалить заявку
func (db *DB) DeleteRequest(ctx context.Context, requestID uint64) error {
	const q = `DELETE FROM depir_inventory_control.requests WHERE id=$1::int`
	_, err := db.pool.Exec(ctx, q, requestID)
	return err
}

// SelectUsers - все пользователи из мегаплана
func (db *DB) SelectUsers(ctx context.Context) ([]MegaplanUser, error) {
	const q = `
	SELECT
		up.userid
		, up.shortname
		, up.fio
		, up.depid
		, up.department
		, up."position"
		, COALESCE(rs.role, 'customer')
	FROM
		public.user_profiles up
	LEFT JOIN depir_inventory_control.roles_settings rs ON
		rs.user_id = up.userid
	WHERE up.depid = ANY($1)`
	rows, err := db.pool.Query(ctx, q, db.departments)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users = make([]MegaplanUser, 0)
	for rows.Next() {
		var u MegaplanUser
		if err := rows.Scan(
			&u.ID,
			&u.Shortname,
			&u.FIO,
			&u.DepartmentID,
			&u.DepartmentLabel,
			&u.Position,
			&u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// validateRole - валидация значения роли пользователя
func validateRole(s string) error {
	var availableRoles = map[string]struct{}{
		CUSTOMER: {},
		EXECUTOR: {},
		ADMIN:    {},
	}
	if _, ok := availableRoles[s]; ok {
		return nil
	}
	return errUnavailableRole
}

// ChangeRole - изменение роли пользователя
func (db *DB) ChangeRole(ctx context.Context, mu MegaplanUser) (err error) {
	if err := validateRole(mu.Role); err != nil {
		return err
	}
	var exists bool
	if err := db.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM depir_inventory_control.roles_settings rs WHERE rs.user_id = $1)`, mu.ID).Scan(&exists); err != nil {
		return err
	}
	if exists {
		_, err = db.pool.Exec(ctx, `UPDATE depir_inventory_control.roles_settings SET role=$2 WHERE user_id=$1`, mu.ID, mu.Role)
	} else {
		_, err = db.pool.Exec(ctx, `INSERT INTO depir_inventory_control.roles_settings (user_id, role) VALUES($1, $2)`, mu.ID, mu.Role)
	}
	return err
}

// GetUserRoles - роли пользователя
func (db *DB) GetUserRoles(ctx context.Context, userID uint64) (role string) {
	const q = `SELECT COALESCE(rs.role, 'customer') FROM depir_inventory_control.roles_settings rs WHERE rs.user_id = $1::int LIMIT 1`
	db.pool.QueryRow(ctx, q, userID).Scan(&role)
	if role == "" {
		role = "customer"
	}
	return
}

// SelectUsersRoles - получить всех юзеров и их роли
func (db *DB) SelectUsersRoles(ctx context.Context) (map[uint64]string, error) {
	const q = `SELECT rs.user_id , rs."role" FROM depir_inventory_control.roles_settings rs`
	var ur = make(map[uint64]string)
	rows, err := db.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			userID uint64
			role   string
		)
		if err := rows.Scan(&userID, &role); err != nil {
			return nil, err
		}
		ur[userID] = role
	}
	return ur, rows.Err()
}

// GetNotifiedInfo - получить инфо о неотправленных уведомлениях
func (db *DB) GetNotifiedInfo(ctx context.Context, requestID uint64) ([]NotifiedInfo, error) {
	const q = `
	SELECT
		r.id AS request_id
		, u.email AS customer_email
		, s.id
		, s."label"
		, COALESCE(up.shortname, '') AS executor
		, COALESCE(up2.shortname, '') AS customer
		, COALESCE(to_char(r.postponed, 'DD.MM.YYYY'), '') AS postponed
		, COALESCE(r.deposition_reason, '') AS deposition_reason
		, COALESCE(r.refused_reason, '') AS deposition_reason
		, r.issued_comment
	FROM
			depir_inventory_control.requests r
	INNER JOIN depir_inventory_control.journal j ON
		j.request_id = r.id
	INNER JOIN public.users u ON
		u.id = r.customer_id
	LEFT JOIN public.user_profiles up ON
		up.userid = r.executor_id
	LEFT JOIN public.user_profiles up2 ON
		up2.userid = r.customer_id
	INNER JOIN depir_inventory_control.statuses s ON
		s.id = r.status_id
	WHERE
		r.id = $1::int AND
		j.status_id = ANY(ARRAY[2,4,5,6]) AND
		j.is_notified IS FALSE`
	rows, err := db.pool.Query(ctx, q, requestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var nis = make([]NotifiedInfo, 0)
	for rows.Next() {
		var ni NotifiedInfo
		if err := rows.Scan(
			&ni.RequestID,
			&ni.RecipientEmail,
			&ni.StatusID,
			&ni.StatusLabel,
			&ni.Exeutor,
			&ni.Customer,
			&ni.PostponedDate,
			&ni.DepositionReason,
			&ni.RefusedReason,
			&ni.IssuedComment); err != nil {
			return nil, err
		}
		nis = append(nis, ni)
	}
	return nis, rows.Err()
}

// ChangeStatusNotified - поставить отметку в журнале, что уведомление отправлено
func (db *DB) ChangeStatusNotified(ctx context.Context, requestID, statusID uint64) (err error) {
	const q = `UPDATE depir_inventory_control.journal SET is_notified=TRUE WHERE request_id = $1::int AND status_id = $2::int AND is_notified IS FALSE`
	_, err = db.pool.Exec(ctx, q, requestID, statusID)
	return
}

// GetAvailableExecutors - список доступных исполнителей
func (db *DB) GetAvailableExecutors(ctx context.Context) ([]User, error) {
	const q = `
	SELECT
		uj.id
		, uj.fio
		, uj.shortname
		, uj.contactinfo
	FROM
		depir_inventory_control.roles_settings rs
		, select_user_profile_json_v3(rs.user_id) AS uj
	WHERE
		rs.role = 'executor'
	ORDER BY
		uj.shortname`
	rows, err := db.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users = make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.FIO, &u.Shortname, &u.ContactInfo); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// SaveChatID - сохранить чат для уведомлений
func (db *DB) SaveChatID(ctx context.Context, chatID int64, enabled bool) error {
	const update = `UPDATE depir_inventory_control.tg_chats SET enabled=$2::bool WHERE chat_id=$1::int8`
	const insert = `INSERT INTO depir_inventory_control.tg_chats (chat_id, enabled) VALUES($1::int8, $2::bool)`
	if cmd, err := db.pool.Exec(ctx, update, chatID, enabled); err != nil {
		return err
	} else if cmd.RowsAffected() == 0 {
		if _, err := db.pool.Exec(ctx, insert, chatID, enabled); err != nil {
			return err
		}
	}
	return nil
}

// SelectChatsTG - получить список ID чатов для нотификации
func (db *DB) SelectChatsTG(ctx context.Context) (chatsID []int64, err error) {
	chatsID = make([]int64, 0)
	const q = `SELECT COALESCE(array_agg(tc.chat_id), '{}'::int8[]) FROM depir_inventory_control.tg_chats tc WHERE tc.enabled IS TRUE`
	err = db.pool.QueryRow(ctx, q).Scan(&chatsID)
	return
}

// ActualizePostponedUntilToday - актуализировать заявки со статусом "отложено", перевод в статус "в работе"
func (db *DB) ActualizePostponedUntilToday(ctx context.Context) (requestsID []uint64, err error) {
	requestsID = make([]uint64, 0)
	const q = `
	WITH actualized AS (
		UPDATE
			depir_inventory_control.requests
		SET
			status_id = 3
			, postponed = NULL
		WHERE
			id IN (
				SELECT
					r.id
				FROM
					depir_inventory_control.requests r
				WHERE
					r.status_id = 4
					AND r.postponed <= now()::date
			)
	RETURNING id
	)
	SELECT
		COALESCE(array_agg(id), '{}'::int4[])
	FROM
		actualized`
	err = db.pool.QueryRow(ctx, q).Scan(&requestsID)
	return
}

// CheckingReturningAfterIssued - проверка перевел ли заказчик заявку обратно в работу
func (db *DB) CheckingReturningAfterIssued(ctx context.Context, ir ItemsRequest, userID uint64) (yes bool) {
	if ir.Customer.ID != userID {
		return false
	}
	const q = `SELECT j.status_id FROM depir_inventory_control.journal j WHERE j.request_id = $1 ORDER BY changed DESC LIMIT 2`
	rows, err := db.pool.Query(ctx, q, ir.ID)
	if err != nil {
		log.Println("ERROR CheckingReturningAfterIssued:", err)
		return false
	}
	defer rows.Close()
	var statusIDs = make([]int64, 0, 2)
	for rows.Next() {
		var sid int64
		if err := rows.Scan(&sid); err != nil {
			log.Println("ERROR CheckingReturningAfterIssued:", err)
			return false
		}
		statusIDs = append(statusIDs, sid)
	}
	if len(statusIDs) < 2 {
		return false
	}
	if statusIDs[1] == 6 && statusIDs[0] == 3 {
		return true
	}
	return false
}

// GetFakeUser - подстановка фейкового юзера
func (db *DB) GetFakeUser(ctx context.Context, userID uint64, i interface{}) (err error) {
	const q = `
	SELECT
		row_to_json(fu.*)
	FROM
		(
			SELECT
				up.userid::text AS id
				, up.fio AS name
				, up."position"
				, jsonb_build_object(
					'id'
					, up.depid::text
					,'name'
					, up.department
				) AS department
				, jsonb_build_object(
					'path'
					, u.avatar
				) AS avatar
			FROM
				public.user_profiles AS up
			INNER JOIN public.users AS u ON
				u.id = up.userid
			WHERE
				up.userid = $1::int
			LIMIT 1
		) AS fu`
	err = db.pool.QueryRow(ctx, q, userID).Scan(i)
	return
}

// MatchContacts - поиск контактов пользователя из телефонного справочника
func (db *DB) MatchContacts(ctx context.Context, userID uint64, contact interface{}) {
	const q = `
	SELECT
		cont.contact
	FROM
		public.user_profiles AS up
	INNER JOIN LATERAL (
			SELECT
				*
			FROM
				phonebook.phonebooks_data p
			WHERE
				(
					p.contact ->> 'fio'
				) ILIKE up.fio
		) AS cont ON
		TRUE
	WHERE
		up.userid = $1::int
	LIMIT 1`
	if err := db.pool.QueryRow(ctx, q, userID).Scan(contact); err != nil {
		log.Println("ERROR MatchContacts:", err)
	}
}

func (db *DB) SelectDataPDF(ctx context.Context, requestID uint64) (RequestDataPDF, error) {
	const q = `
	SELECT
		id
		,created
		,customer
		,customer_fullname
		,tlf
		,office_number
		,department
		,customer_comment
		,executor
		,items
	FROM
		depir_inventory_control.issuance_reports
	WHERE
		id = $1::int
	LIMIT 1`
	var rdp RequestDataPDF
	if err := db.pool.QueryRow(ctx, q, requestID).Scan(
		&rdp.ID,
		&rdp.Created,
		&rdp.Customer,
		&rdp.CustomerFullname,
		&rdp.TLF,
		&rdp.OfficeNumber,
		&rdp.Department,
		&rdp.CustomerComment,
		&rdp.Executor,
		&rdp.Items,
	); err != nil {
		return rdp, err
	}
	for i := range rdp.Items {
		rdp.Items[i].N = i + 1
	}
	return rdp, nil
}

func (db *DB) GetAllImages(ctx context.Context, sm *sync.Map) error {
	const q = `
	SELECT
		file_uuid
		, last_modified
		, photo_64
	FROM
		depir_inventory_control.warehouse_items
	WHERE
		file_uuid IS NOT NULL`
	rows, err := db.pool.Query(ctx, q)
	if err != nil {
		return err
	}
	defer rows.Close()
	// clean cache
	sm.Range(func(key, value any) bool {
		sm.Delete(key)
		return true
	})
	for rows.Next() {
		var ic ImageCache
		var b64image string
		var lm time.Time
		if err := rows.Scan(
			&ic.Filename,
			&lm,
			&b64image,
		); err != nil {
			return err
		}
		ic.parseTime(lm)
		if err := ic.parseBase64image(b64image); err != nil {
			return err
		}
		sm.Store(ic.Filename, ic)
	}
	return nil
}

// DeleteImage - удалить фотографию
func (db *DB) DeleteImage(ctx context.Context, itemID uint64) (err error) {
	const q = `
	UPDATE
		depir_inventory_control.warehouse_items
	SET
		photo_64 = ''
		, file_uuid = NULL
		, last_modified = now()
	WHERE
		id = $1::int`
	_, err = db.pool.Exec(ctx, q, itemID)
	return
}

// SetImage - обновить фотографию
func (db *DB) SetImage(ctx context.Context, imageID uint64, b64image string) (str string, err error) {
	const q = `
	UPDATE
		depir_inventory_control.warehouse_items
	SET
		photo_64 = $2::text
		, file_uuid = uuid_generate_v4()
		, last_modified = now()
	WHERE
		id = $1::int
	RETURNING concat('files/image/', file_uuid::text, '.jpeg')`
	err = db.pool.QueryRow(ctx, q, imageID, b64image).Scan(&str)
	return
}

// SearchUser - поиск юзера для подстановки
func (db *DB) SearchUser(ctx context.Context, search string) ([]User, error) {
	search = strings.Join(strings.Split(search, " "), "%")
	const q = `
	SELECT
		up.userid
		, up.fio
		, up.shortname
		, u.avatar
		, cont.contact
	FROM
		public.user_profiles AS up
	INNER JOIN public.users AS u ON
		u.id = up.userid
	INNER JOIN LATERAL (
		SELECT
			p.contact
		FROM
			phonebook.phonebooks_data p
		WHERE
			(
				p.contact ->> 'fio'
			) ILIKE up.fio
		) AS cont ON
		TRUE
	WHERE up.fio ILIKE CONCAT('%', $1::text, '%')`
	rows, err := db.pool.Query(ctx, q, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users = make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID,
			&u.FIO,
			&u.Shortname,
			&u.Avatar,
			&u.Contacts,
		); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
