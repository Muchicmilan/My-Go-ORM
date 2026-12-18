package parser

import (
	"QueryBuilderLib/pkg/database/entity"
	"QueryBuilderLib/pkg/database/type"
	"QueryBuilderLib/pkg/database/utils/naming"
	"errors"
	"reflect"
	"strings"
)

var tableMarkerType = reflect.TypeOf(_type.Table{})

func FetchTableMetadata(m entity.DatabaseEntity) (*_type.TableMetadata, error) {
	t := reflect.TypeOf(m)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, errors.New("model must be a struct")
	}

	var columns []string
	var primaryKey []string
	var generatedColumns []string
	var defaultColumns []string
	var tableName string
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Type == tableMarkerType {
			if name := field.Tag.Get("table"); name != "" {
				tableName = name
			}
		}
		if !field.IsExported() {
			continue
		}

		tags := strings.Split(field.Tag.Get("db"), ",")

		if tags[0] == "-" {
			continue
		}
		//Fallback in case the tag was not used to be deprecated
		if tags[0] == "" || !naming.IsSnakeCase(tags[0]) {
			columns = append(columns, naming.ToSnakeCase(field.Name))
		}
		for i := range tags {
			switch tags[i] {
			case string(_type.Primary):
				primaryKey = append(primaryKey, tags[0])
				break
			case string(_type.Generated):
				generatedColumns = append(generatedColumns, tags[0])
				break
			case string(_type.Default):
				defaultColumns = append(defaultColumns, tags[0])
				break
			default:
				columns = append(columns, tags[0])
				break
			}
		}
		if tableName == "" {
			tableName = naming.ToSnakeCase(t.Name())
		}
		if len(columns) == 0 {
			for i := 0; i < t.NumField(); i++ {
				columns = append(columns, naming.ToSnakeCase(t.Field(i).Name))
			}
		}

	}
	meta := &_type.TableMetadata{
		TableName:         tableName,
		Columns:           columns,
		PrimaryKeyColumns: primaryKey,
		GeneratedColumns:  generatedColumns,
		DefaultColumns:    defaultColumns,
	}
	return meta, nil
}

func FetchColumnNamesWithoutMetadata[T entity.DatabaseEntity](model *T, fields ...any) ([]string, error) {
	modelVal := reflect.ValueOf(model)

	for modelVal.Kind() == reflect.Ptr || modelVal.Kind() == reflect.Interface {
		modelVal = modelVal.Elem()
	}

	if modelVal.Kind() != reflect.Struct {
		return []string{}, errors.New("FetchColumnNamesWithoutMetadata: model must be a struct")
	}

	if !modelVal.CanAddr() {
		return []string{}, errors.New("FetchColumnNamesWithoutMetadata: model must be addressable")
	}

	structType := modelVal.Type()
	selectColumns := []string{}

	for i := range fields {
		fieldType := reflect.TypeOf(fields[i])
		if fieldType.Kind() != reflect.Ptr {
			return []string{}, errors.New("fields must be pointers")
		}
		for j := 0; j < modelVal.NumField(); j++ {
			if modelVal.Field(j).CanAddr() && modelVal.Field(j).CanInterface() {
				if fields[i] == modelVal.Field(j).Addr().Interface() {
					tag := strings.Split(structType.Field(j).Tag.Get("db"), ",")
					selectColumns = append(selectColumns, tag[0])
				}
			}
		}
	}
	return selectColumns, nil
}

func MultiFetchColumnNames(models []entity.DatabaseEntity, fields ...any) (map[entity.DatabaseEntity][]string, error) {
	var columnNames = make(map[entity.DatabaseEntity][]string)
	for i := range models {
		columns, _ := FetchColumnNamesWithoutMetadata(&models[i], fields...)
		if columns != nil {
			columnNames[models[i]] = columns
		}
	}
	if len(columnNames) == 0 {
		return nil, errors.New("EntityValidator: no columns found")
	}
	return columnNames, nil
}
