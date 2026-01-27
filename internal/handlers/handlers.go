package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func RootHandler() []byte {
	data, err := os.ReadFile("index.html")
	if err != nil {
		log.Fatal(err)
	}

	return data
}

func UploadHandler(r *http.Request) []byte {
	err := r.ParseForm()
	if err != nil {
		log.Fatal(err) // TODO
		return nil
	}
	err = r.ParseMultipartForm(1000)
	if err != nil {
		log.Fatal(err) // TODO
		return nil
	}
	morseFiles := r.MultipartForm.File["myFile"]
	morseFileRaw := morseFiles[0]

	morseFile, err := morseFileRaw.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer morseFile.Close()

	data := make([]byte, 1000) // Проверь что слайс не обрезается на 1000 байтов, передай файл чуть больше
	_, err = morseFile.Read(data)
	if err != nil {
		log.Fatal(err) // TODO
		return nil
	}

	convertedText, err := service.ConvertToOpposite(data)

	// create file
	localfile, err := os.Create(time.Now().UTC().String() + filepath.Ext(morseFileRaw.Filename))
	if err != nil {
		log.Fatal(err)
		return nil
	}
	// defer file.Close()

	// записать в файл convertedText на строчке 50 который
	_, err = localfile.WriteString(convertedText)
	if err != nil {
		fmt.Println("Ошибка при записи в файл:", err)
		return []byte(convertedText)
	}
	// вернуть результат конвертации строки
	return []byte(convertedText)
}
