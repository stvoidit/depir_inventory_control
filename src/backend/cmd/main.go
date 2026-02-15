package main

import (
	"context"
	"inventory_control/config"
	"inventory_control/store"
	"os"

	"github.com/xuri/excelize/v2"
)

func main() {
	cnf, err := config.LoadConfigFromFile("../config.json")
	if err != nil {
		panic(err)
	}
	db, err := store.NewDB(cnf.DB.Host, cnf.DB.Port, cnf.DB.Login, cnf.DB.Password, "megaplan", cnf.DB.Departments)
	if err != nil {
		panic(err)
	}
	var ctx = context.Background()
	pool := db.GetPool()

	rows, err := pool.Query(ctx, `SELECT
	wi.id
	, wi.label
	, wi.remains
	, wi.m_unit
	, wi.deleted
FROM
	depir_inventory_control.warehouse_items wi
ORDER BY
	wi.deleted , wi.id`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	var items = make([]store.WarehouseItem, 0)
	for rows.Next() {
		var wi store.WarehouseItem
		if err := rows.Scan(&wi.ID, &wi.Label, &wi.Remains, &wi.Unit, &wi.Deleted); err != nil {
			panic(err)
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
		for j, h := range headers {
			f.SetCellStr(sheet, getCord(j+1, 1), h)
		}
		for i, width := range colsWidth {
			colname, _ := excelize.ColumnNumberToName(i + 1)
			f.SetColWidth(sheet, colname, colname, width)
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
	w, _ := os.Create("warehouse.xlsx")
	defer w.Close()
	if _, err := f.WriteTo(w); err != nil {
		panic(err)
	}
}
