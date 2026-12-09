package auth

import (
	"encoding/json"
	"log"
	"os"
)


type MyStruct struct {
    StructData string `json:"StructData"`
}

func GenerateTokens(filename string, token string){
	_, err := os.Stat(filename)
	if os.IsNotExist(err){
		_, err := os.Create(filename)
		if err != nil{
			log.Println(err.Error())
			return
		}
	}


	file, err := os.ReadFile(filename)
	if err != nil{
		log.Println(err.Error())
		return
	}

	data := []string{}

	json.Unmarshal(file, &data)

	newStruct := token

	data = append(data, newStruct)
	
	dataBytes, err := json.Marshal(data)
	if err != nil{
		log.Println(err.Error())
		return
	}

	err = os.WriteFile(filename, dataBytes, 0644)
	if err != nil{
		log.Println(err.Error())
	}

	log.Printf("Appended token to file: %v\n", token)

}