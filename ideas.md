```go
func resolveField(models []any, fieldPtr any) (tableName string, colName string, err error) {
fpVal := reflect.ValueOf(fieldPtr)
if fpVal.Kind() != reflect.Ptr {
return "", "", errors.New("expected pointer to struct field (e.g. &order.ID)")
}
targetAddr := fpVal.Pointer()

	for _, m := range models {
		mVal := reflect.ValueOf(m)
		if mVal.Kind() != reflect.Ptr || mVal.Elem().Kind() != reflect.Struct {
			continue
		}

		baseAddr := mVal.Pointer()
		t := mVal.Elem().Type()

		// Check if fieldPtr lives inside this struct's memory range
		if targetAddr < baseAddr || targetAddr >= baseAddr+t.Size() {
			continue
		}

		offset := targetAddr - baseAddr
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			// Checking f.Type avoids matching a 0-byte marker field at offset 0
			if f.Offset == offset && f.Type == fpVal.Elem().Type() {
				col := f.Tag.Get("db")
				if col == "" {
					col = ToSnakeCase(f.Name)
				}
				meta, _ := FetchTableMetadata(m)
				return meta.TableName, col, nil
			}
		}
	}

	return "", "", errors.New("field does not belong to any model in From/Join")
}
```