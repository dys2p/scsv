package scsv

import (
	"bufio"
	"bytes"
	"encoding"
	"encoding/csv"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

var ISO8859_1 = charmap.ISO8859_1.NewDecoder()

// struct tag can contain multiple names, e. g. `csv:"col,oldCol"`
func ReadAll[T any](r *csv.Reader) ([]T, error) {
	// map struct tag to struct field name
	var tags = make(map[string]string)
	t := reflect.TypeFor[T]()
	for i := range t.NumField() { // reflect.VisibleFields(reflect.ValueOf(*new(T)).Type()) {
		field := t.Field(i)
		csvTag := field.Tag.Get("csv")
		if csvTag == "" || csvTag == "-" {
			continue
		}
		for _, val := range strings.Split(csvTag, ",") {
			if fn, ok := tags[val]; ok {
				return nil, fmt.Errorf("struct tag value %s is mapped to multiple field names: %s, %s", val, fn, field.Name)
			}
			tags[val] = field.Name
		}
	}

	// map column index to struct field name
	var fieldNames = make([]string, len(tags))
	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("reading headers: %w", err)
	}
	for i, header := range headers {
		if fieldName, ok := tags[header]; ok {
			fieldNames[i] = fieldName
		} else {
			return nil, fmt.Errorf(`csv column "%s" not found in struct`, header)
		}
	}

	// read CSV data
	var result []T
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading row %v: %w", row, err)
		}

		var record T
		reflectRecord := reflect.ValueOf(&record).Elem()
		for i, val := range row {
			if fieldNames[i] == "_" {
				continue
			}
			field := reflectRecord.FieldByName(fieldNames[i])

			kind := field.Type().Kind()
			switch {
			// check TextUnmarshaler before string
			case field.Addr().Type().Implements(reflect.TypeFor[encoding.TextUnmarshaler]()):
				err := field.Addr().Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(val))
				if err != nil {
					return nil, err
				}
			case kind == reflect.Bool:
				val = strings.TrimSpace(val)
				val = strings.ToLower(val)
				boolVal := val == "true" || val == "yes"
				field.SetBool(boolVal)
			case kind == reflect.Float64:
				if val != "" {
					floatVal, err := strconv.ParseFloat(val, 64)
					if err != nil {
						return nil, err
					}
					field.SetFloat(floatVal)
				}
			case kind == reflect.Int || kind == reflect.Int8 || kind == reflect.Int16 || kind == reflect.Int32 || kind == reflect.Int64:
				if val != "" {
					intVal, err := strconv.ParseInt(val, 10, 0)
					if err != nil {
						return nil, err
					}
					field.SetInt(intVal)
				}
			case kind == reflect.String:
				val = strings.Join(strings.Fields(val), " ") // for backwards compatibility, TODO remove
				field.SetString(val)
			default:
				return nil, fmt.Errorf("unsupported field type: %s", kind)
			}
		}
		result = append(result, record)
	}
	return result, nil
}

func ReadFile[T any](path string, skipLines int, comma rune, transformer transform.Transformer) ([]T, error) {
	return ReadFileFS[T](os.DirFS(filepath.Dir(path)), filepath.Base(path), skipLines, comma, transformer)
}

func ReadFileFS[T any](fsys fs.FS, path string, skipLines int, comma rune, transformer transform.Transformer) ([]T, error) {
	file, err := fsys.Open(path)
	if err != nil {
		return nil, err
	}

	// transform
	var fileReader io.Reader = file
	if transformer != nil {
		fileReader = transform.NewReader(file, transformer)
	}

	// need buffered reader for Peek and ReadLine
	bufReader := bufio.NewReader(fileReader)

	// skip UTF-8 BOM
	maybeBOM, err := bufReader.Peek(3)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(maybeBOM, []byte{0xef, 0xbb, 0xbf}) {
		bufReader.Discard(3)
	}

	// skip lines
	for range skipLines {
		bufReader.ReadLine()
	}

	r := csv.NewReader(bufReader)
	r.Comma = comma
	r.Comment = '#'
	return ReadAll[T](r)
}
