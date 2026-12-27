package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// how many columns of the csv we use (the file has more)
const minColumns = 9

type Ubs struct {
	lat      float64
	lon      float64
	codMunic uint32
	codCnes  uint32
	name     string
	address  string
	phone    string
}

func convertLine(attributes []string) (Ubs, error) {
	// the second param is the precision: with 32 the decimal places would be lost
	lat, err := strconv.ParseFloat(attributes[0], 64)
	if err != nil {
		return Ubs{}, fmt.Errorf("invalid latitude: %w", err)
	}
	lon, err := strconv.ParseFloat(attributes[1], 64)
	if err != nil {
		return Ubs{}, fmt.Errorf("invalid longitude: %w", err)
	}
	codMunic, err := strconv.ParseUint(attributes[2], 10, 32)
	if err != nil {
		return Ubs{}, fmt.Errorf("invalid cod_munic: %w", err)
	}
	codCnes, err := strconv.ParseUint(attributes[3], 10, 32)
	if err != nil {
		return Ubs{}, fmt.Errorf("invalid cod_cnes: %w", err)
	}

	return Ubs{
		lat:      lat,
		lon:      lon,
		codMunic: uint32(codMunic),
		codCnes:  uint32(codCnes),
		name:     attributes[4],
		address:  attributes[5] + " " + attributes[6] + " " + attributes[7],
		phone:    attributes[8],
	}, nil
}

// receives an io.Reader, so it works with a response body, a file or a string
func convertToStruct(body io.Reader) ([]Ubs, error) {
	// strings.Split(line, ",") would break in values with comma, like "Street A, 10". The csv lib handles it.
	// It also returns an error if a line has a different number of columns than the header
	reader := csv.NewReader(body)

	// skip the header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("fail to read the header: %w", err)
	}
	if len(header) < minColumns {
		return nil, fmt.Errorf("expected at least %d columns, got %d", minColumns, len(header))
	}

	list := []Ubs{}
	for { // infinite loop
		attributes, err := reader.Read()
		if err == io.EOF { // end of the file
			return list, nil
		}
		if err != nil { // ex: the connection was lost in the middle of the download
			return nil, fmt.Errorf("fail to read the csv: %w", err)
		}

		ubs, err := convertLine(attributes)
		if err != nil {
			line, _ := reader.FieldPos(0) // read the current line again, to show it completely in the error message
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		list = append(list, ubs)
	}
}

func readFromUrl() ([]Ubs, error) {
	// http.Get has no timeout: if the server hangs, the program hangs forever.
	client := http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get("https://repositorio.dados.gov.br/saude/unidades-saude/unidade-basica-saude/ubs.csv")
	if err != nil {
		return nil, fmt.Errorf("fail to connect with URL: %w", err)
	}
	defer resp.Body.Close()

	// check if http code = 200
	if resp.StatusCode != http.StatusOK {
		// err is nil here, so we need to create a new error
		return nil, fmt.Errorf("fail in http call. Status: %d", resp.StatusCode)
	}

	// reads the body as a stream, without loading the entire file in the memory
	ubsList, err := convertToStruct(resp.Body)
	if err != nil {
		return nil, err
	}
	if len(ubsList) == 0 {
		return nil, errors.New("the csv has no UBS")
	}

	return ubsList, nil
}

func main() {
	ubsList, err := readFromUrl()
	if err != nil {
		fmt.Println("Error trying to get the UBS:", err.Error())
		return
	}

	fmt.Println("Total:", len(ubsList))
	fmt.Printf("Last: %+v\n", ubsList[len(ubsList)-1])
}
