package store

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

// insetJournalWarehouseManual - запись в журнал события изменения остатка вручную
func (db *DB) insetJournalWarehouseManual(ctx context.Context, tx pgx.Tx, itemID, userID uint64, quantity int64) (err error) {
	const q = `
	INSERT INTO
		depir_inventory_control.journal_warehouse
		(
			item_id
			, quantity_before
			, quantity_after
			, event_user_id
			, event_type
		)
	SELECT
		wi.id
		, wi.remains
		, $3::int4
		, $2::int4
		, 'manual'
	FROM
		depir_inventory_control.warehouse_items wi
	WHERE
		wi.id = $1::int4
		AND wi.remains != $3::int4
	LIMIT 1`
	_, err = tx.Exec(ctx, q, itemID, userID, quantity)
	return
}

// SelectWarehouseItems - выборка всех итемов справочника
func (db *DB) SelectWarehouseItems(ctx context.Context) ([]WarehouseItem, error) {
	const q = `
	SELECT
		wi.id
		, wi."label"
		, wi.m_unit
		, CASE
			WHEN wi.file_uuid IS NOT NULL THEN concat(
			'files/image/'
			, wi.file_uuid::TEXT
			, '.jpeg'
			)
			ELSE ''
		END
		, wi.deleted
		, wi.remains
		, rs.quantity_reserve
		, wi.remains_limits
	FROM
		depir_inventory_control.warehouse_items wi
	LEFT JOIN depir_inventory_control.reserves AS rs ON
		rs.item_id = wi.id
	ORDER BY
		wi.deleted
		, wi.id DESC`
	var data = make([]WarehouseItem, 0)
	rows, err := db.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var wi WarehouseItem
		if err := rows.Scan(
			&wi.ID,
			&wi.Label,
			&wi.Unit,
			&wi.PhotoB64,
			&wi.Deleted,
			&wi.Remains,
			&wi.QuantityReserve,
			&wi.RemainsLimits); err != nil {
			return nil, err
		}
		data = append(data, wi)
	}
	return data, rows.Err()
}

// InsertWarehouseItem - добавить новый предмет
func (db *DB) InsertWarehouseItem(ctx context.Context, wi WarehouseItem) (err error) {
	if err := wi.TranscodingImage(); err != nil {
		return err
	}
	var trimmedLabel = strings.TrimSpace(wi.Label)
	var exists bool
	if err := db.pool.QueryRow(ctx, `SELECT lower($1::TEXT) IN (SELECT lower(wi."label") FROM depir_inventory_control.warehouse_items wi)`, trimmedLabel).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return errors.New("предмет уже есть в каталоге")
	}
	const q = `INSERT INTO depir_inventory_control.warehouse_items ("label", m_unit)
	VALUES(
		$1
		, $2
		)`
	_, err = db.pool.Exec(ctx, q,
		trimmedLabel,
		wi.Unit)
	return
}

// UpdateWarehouseItem - изменить предмет
func (db *DB) UpdateWarehouseItem(ctx context.Context, userID uint64, wi WarehouseItem) (err error) {
	if err := wi.TranscodingImage(); err != nil {
		return err
	}
	const q = `
	UPDATE
		depir_inventory_control.warehouse_items
	SET
		"label"=$2
		, m_unit=$3
		, deleted=$4
		, remains=$5::int
		, remains_limits=$6::jsonb
		, last_modified=now()
	WHERE id=$1`
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := db.insetJournalWarehouseManual(ctx, tx, wi.ID, userID, wi.Remains); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, q,
		wi.ID,
		strings.TrimSpace(wi.Label),
		wi.Unit,
		wi.Deleted,
		wi.Remains,
		wi.RemainsLimits,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (db *DB) DownloadWarehouseItemsXLSX(ctx context.Context, w io.Writer) error {
	const q = `
	SELECT
		wi.id
		, wi.label
		, wi.remains
		, wi.m_unit
		, wi.deleted
	FROM
		depir_inventory_control.warehouse_items wi
	ORDER BY
		wi.deleted , wi.id`
	rows, err := db.pool.Query(ctx, q)
	if err != nil {
		return err
	}
	defer rows.Close()
	var items = make([]WarehouseItem, 0)
	for rows.Next() {
		var wi WarehouseItem
		if err := rows.Scan(
			&wi.ID,
			&wi.Label,
			&wi.Remains,
			&wi.Unit,
			&wi.Deleted); err != nil {
			return err
		}
		items = append(items, wi)
	}

	var getCord = func(col, row int) string {
		cord, _ := excelize.CoordinatesToCellName(col, row)
		return cord
	}

	f := excelize.NewFile()
	defer f.Close()
	const (
		sheetNameCurrent = "Текущие"
		sheetNameDeleted = "Удалённые"
	)
	f.NewSheet(sheetNameCurrent)
	f.NewSheet(sheetNameDeleted)
	f.DeleteSheet("Sheet1")

	var headers = [...]string{
		"№",
		"Наименование",
		"Количество",
		"Ед. измерения",
	}
	var colsWidth = [...]float64{
		10, 120, 15, 20,
	}
	for _, sheet := range [...]string{sheetNameCurrent, sheetNameDeleted} {
		for i, h := range headers {
			f.SetCellStr(sheet, getCord(i+1, 1), h)
			colname, _ := excelize.ColumnNumberToName(i + 1)
			f.SetColWidth(sheet, colname, colname, colsWidth[i])
		}
	}
	var (
		rowCurrent = 1
		rowDeleted = 1
	)
	for _, item := range items {
		var rowNumber int
		var sheetname string
		if item.Deleted {
			sheetname = sheetNameDeleted
			rowCurrent++
			rowNumber = rowCurrent
		} else {
			sheetname = sheetNameCurrent
			rowDeleted++
			rowNumber = rowDeleted
		}
		f.SetCellInt(sheetname, getCord(1, rowNumber), rowNumber-1)
		f.SetCellStr(sheetname, getCord(2, rowNumber), item.Label)
		f.SetCellInt(sheetname, getCord(3, rowNumber), int(item.Remains))
		f.SetCellStr(sheetname, getCord(4, rowNumber), item.Unit)
	}
	_, err = f.WriteTo(w)
	return err
}

func (db *DB) GetJournalWarehouseItem(ctx context.Context, itemID uint64) ([]JournalWarehouse, error) {
	const q = `
	SELECT
		jw.event_time
		, jw.event_id
		, jw.item_id
		, jw.quantity_before
		, jw.quantity_after
		, jw.event_user_id
		, jw.event_type
		, CASE
			WHEN up.userid IS NULL THEN pg_catalog.jsonb_build_object(
				'id'
				, 0
				, 'shortname'
				, 'service'
			)
			ELSE pg_catalog.jsonb_build_object(
				'id'
				, up.userid
				, 'shortname'
				, up.shortname
			)
		END AS "user"
	FROM
		depir_inventory_control.journal_warehouse AS jw
	LEFT JOIN public.user_profiles AS up ON
		up.userid = jw.event_user_id
	WHERE
		jw.item_id = $1::int4
	ORDER BY
		jw.event_time DESC`
	rows, err := db.pool.Query(ctx, q, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var data = make([]JournalWarehouse, 0)
	for rows.Next() {
		var jw JournalWarehouse
		if err := rows.Scan(
			&jw.EventTime,
			&jw.EventID,
			&jw.ItemID,
			&jw.QuantityBefore,
			&jw.QuantityAfter,
			&jw.EventUserID,
			&jw.EventType,
			&jw.User,
		); err != nil {
			return nil, err
		}
		data = append(data, jw)
	}
	return data, nil
}
