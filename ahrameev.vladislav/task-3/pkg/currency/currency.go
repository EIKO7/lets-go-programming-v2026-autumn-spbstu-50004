package currency

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type ValCurs struct {
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func ParseXML(data []byte) (ValCurs, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	var valCurs ValCurs

	if err := decoder.Decode(&valCurs); err != nil {
		return ValCurs{}, fmt.Errorf("failed to decode XML: %w", err)
	}

	return valCurs, nil
}

func (v *Valute) UnmarshalXML(decoder *xml.Decoder, startElement xml.StartElement) error {
	var raw struct {
		NumCode  string `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		Value    string `xml:"Value"`
	}

	if err := decoder.DecodeElement(&raw, &startElement); err != nil {
		return fmt.Errorf("failed to decode valute: %w", err)
	}

	numCode := 0

	if raw.NumCode != "" {
		var err error

		numCode, err = strconv.Atoi(raw.NumCode)
		if err != nil {
			return fmt.Errorf("invalid NumCode %q: %w", raw.NumCode, err)
		}
	}

	value, err := parseValue(raw.Value)
	if err != nil {
		return fmt.Errorf("invalid Value %q: %w", raw.Value, err)
	}

	v.NumCode = numCode
	v.CharCode = raw.CharCode
	v.Value = value

	return nil
}

func parseValue(value string) (float64, error) {
	normalized := strings.ReplaceAll(value, ",", ".")

	result, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse value: %w", err)
	}

	return result, nil
}

func SortByValueDescending(valutes []Valute) {
	sort.Slice(valutes, func(left, right int) bool {
		return valutes[left].Value > valutes[right].Value
	})
}
