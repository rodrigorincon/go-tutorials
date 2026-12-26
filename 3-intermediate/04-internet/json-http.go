package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Unit struct { // if the fields are not Capitalized, the unmarshal will not work
	Code int    `json:"codigo_tipo_unidade"`
	Desc string `json:"descricao_tipo_unidade"`
}

type UnitType struct {
	List []Unit `json:"tipos_unidade"`
}

func main() {
	// do the http call
	// DA WAY: resp, err := http.Get("URL")
	// http.Get has no timeout: if the server hangs, the program hangs forever
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://apidadosabertos.saude.gov.br/cnes/tipounidades")
	if err != nil {
		fmt.Println("fail to connect with URL:", err.Error())
		return
	}
	defer resp.Body.Close()

	// check if http code = 200
	if resp.StatusCode != http.StatusOK {
		fmt.Println("Fail in http call. Status:", resp.StatusCode)
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("fail to read the response body:", err.Error())
		return
	}

	unitTypes := UnitType{}
	err = json.Unmarshal(bodyBytes, &unitTypes)
	if err != nil {
		fmt.Println("fail to convert the json to struct:", err.Error())
		return
	}
	for _, unit := range unitTypes.List {
		fmt.Println("Code:", unit.Code, "Description:", unit.Desc)
	}
}
