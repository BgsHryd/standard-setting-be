package service

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/mongo"
	"standard-setting/backend/internal/domain"
)

func canEditCatalogItem(item domain.Item) bool {
	return !item.ReadOnly && (item.UsageStatus == domain.ItemAllocated ||
		(item.UsageStatus == domain.ItemAvailable && item.ProjectID == ""))
}

// Item metadata can be shared by several projects. Touch each affected project
// once to serialize changes with grading and project configuration.
func (s *Service) touchProjectsUsingCatalogItems(ctx context.Context, allocations map[string]string) error {
	if len(allocations) == 0 {
		return nil
	}
	projects, err := s.store.ListProjects(ctx)
	if err != nil {
		return err
	}
	owners := make(map[string]bool, len(allocations))
	for _, projectID := range allocations {
		owners[projectID] = true
	}
	for _, project := range projects {
		used := owners[project.ID]
		for _, subject := range project.Subjects {
			for _, itemID := range subject.ItemIDs {
				if _, allocated := allocations[itemID]; allocated {
					used = true
				}
			}
		}
		if used {
			if err := s.store.TouchProject(ctx, project.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) updateCatalogWorkbookItems(ctx context.Context, f *excelize.File, rows [][]string, headers []string, apply bool) (CatalogWorkbookPreview, error) {
	result := CatalogWorkbookPreview{Rows: []CatalogWorkbookRow{}, Errors: []WorkbookError{}}
	if !reflect.DeepEqual(rows[0], headers) {
		result.Errors = append(result.Errors, WorkbookError{1, "header", strings.Join(rows[0], ", "), "kolom wajib tepat: " + strings.Join(headers, ", ")})
		return result, nil
	}
	type updateRow struct {
		number int
		cells  [5]string
	}
	dataRows := make([]updateRow, 0, len(rows)-1)
	for i, row := range rows[1:] {
		number := i + 2
		for col := range row {
			address, _ := excelize.CoordinatesToCellName(col+1, number)
			formula, err := f.GetCellFormula("Data", address)
			if err != nil {
				return result, err
			}
			if formula != "" {
				result.Errors = append(result.Errors, WorkbookError{number, address, formula, "formula tidak diperbolehkan"})
			}
		}
		if len(row) > len(headers) {
			result.Errors = append(result.Errors, WorkbookError{number, "kolom", "", "kolom tambahan tidak diperbolehkan"})
		}
		var cells [5]string
		for col, value := range row[:min(len(row), len(cells))] {
			cells[col] = strings.TrimSpace(value)
		}
		if cells != [5]string{} {
			dataRows = append(dataRows, updateRow{number, cells})
		}
	}
	result.Count = len(dataRows)
	if result.Count == 0 && len(result.Errors) == 0 {
		result.Errors = append(result.Errors, WorkbookError{2, "baris", "", "isi minimal satu baris data"})
	}
	if len(result.Errors) != 0 {
		return result, nil
	}

	err := s.store.WithTransaction(ctx, func(tx context.Context) error {
		// A transaction retry must recheck every ID and discard the previous preview.
		result.Rows, result.Errors = result.Rows[:0], result.Errors[:0]
		result.Valid = false
		seen := make(map[string]bool, len(dataRows))
		updates := make([]domain.ItemMetadataUpdate, 0, len(dataRows))
		allocations := make(map[string]string)
		for _, row := range dataRows {
			problem := func(column, value, message string) {
				result.Errors = append(result.Errors, WorkbookError{row.number, column, value, message})
			}
			id, key, measureText, categoryText, pValueText := row.cells[0], row.cells[1], row.cells[2], row.cells[3], row.cells[4]
			if id == "" || len([]rune(id)) > 200 || strings.ContainsAny(id, "\r\n\t") {
				problem("id_butir", id, "ID wajib 1–200 karakter tanpa baris baru atau tab")
				continue
			}
			if seen[id] {
				problem("id_butir", id, "ID butir ganda dalam file")
				continue
			}
			seen[id] = true
			item, err := s.store.GetItem(tx, id)
			if errors.Is(err, mongo.ErrNoDocuments) {
				problem("id_butir", id, "ID butir tidak ditemukan di database")
				continue
			}
			if err != nil {
				return err
			}
			if !canEditCatalogItem(item) {
				problem("id_butir", id, "butir yang sudah diuji atau terkunci hanya dapat dilihat")
				continue
			}
			if key == "" && measureText == "" && categoryText == "" && pValueText == "" {
				problem("baris", id, "isi minimal satu nilai yang akan diperbarui")
				continue
			}
			if key != "" {
				if err := domain.ValidateItemMetadata(key, nil); err != nil {
					problem("kj", key, err.Error())
				} else if err := domain.ValidateItemOptions(item.QuestionType, item.OptionCount, key, false); err != nil {
					problem("kj", key, err.Error())
				}
			}
			measure, err := domain.ParseMeasure(measureText)
			if err != nil {
				problem("measure", measureText, err.Error())
			}
			category, err := domain.NormalizeMeasureCategory(categoryText)
			if err != nil {
				problem("kategori_measure", categoryText, err.Error())
			}
			pValue, err := domain.ParsePValue(pValueText)
			if err != nil {
				problem("p_value", pValueText, err.Error())
			}
			updates = append(updates, domain.ItemMetadataUpdate{ItemID: id, KJ: key, Measure: measure, MeasureCategory: category, PValue: pValue})
			result.Rows = append(result.Rows, CatalogWorkbookRow{Row: row.number, ItemID: id, KJ: key, Measure: measure, MeasureCategory: category, PValue: pValue})
			if item.UsageStatus == domain.ItemAllocated {
				allocations[id] = item.ProjectID
			}
		}
		result.Valid = len(result.Errors) == 0
		if !result.Valid || !apply {
			return nil
		}
		updater, ok := s.store.(interface {
			UpdateCatalogItemMetadata(context.Context, []domain.ItemMetadataUpdate) error
		})
		if !ok {
			return errors.New("penyimpanan update butir tidak tersedia")
		}
		if err := s.touchProjectsUsingCatalogItems(tx, allocations); err != nil {
			return err
		}
		return updater.UpdateCatalogItemMetadata(tx, updates)
	})
	result.Applied = err == nil && apply && result.Valid
	return result, err
}
