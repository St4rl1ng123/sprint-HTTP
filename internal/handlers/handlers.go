package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	templateFile, err := os.Open("index.html")
	if err != nil {
		http.Error(w, "Ошибка при открытии файла index.html", http.StatusInternalServerError)
		return
	}
	defer templateFile.Close() //закрываем файл

	//parsing
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошшибка при парсинге: %v", err), http.StatusInternalServerError)
		return
	}

	//rendering
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка при рендеринге: %v", err), http.StatusInternalServerError)
	}
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// parsin from POST
	if r.Method != http.MethodPost {
		http.Error(w, "Нужен метод запроса POST", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(32 << 20) //create parsing with limits
	if err != nil {
		http.Error(w, "Не удалось разобрать форму", http.StatusBadRequest)
		return
	}

	//get file from form
	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Ошибка получения файла", http.StatusBadRequest)
		return
	}
	defer file.Close() //close file

	//Read data of file
	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла", http.StatusBadRequest)
		return
	}

	// Bait reverse in string
	inputString := string(fileData)
	if len(inputString) == 0 {
		http.Error(w, "Файл пуст", http.StatusBadRequest)
	}

	//giving data in func of module service
	convertedString, err := service.ConvertToOpposite(inputString)
	if err != nil {
		http.Error(w, "Ошибка при конвертации", http.StatusInternalServerError)
		return
	}
	if len(convertedString) == 0 {
		http.Error(w, "Конвертация не сработала", http.StatusInternalServerError)
	}

	// create local file
	timestamp := time.Now().UTC().String()
	ext := filepath.Ext(handler.Filename) //получаем расширение из методички
	fileName := fmt.Sprintf("converted_%s%s", timestamp, ext)
	outputFile, err := os.Create(fileName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка при создании файла: %v", err), http.StatusInternalServerError)
		return
	}
	defer outputFile.Close() // don't forget close file

	//writing result in file
	_, err = outputFile.Write([]byte(convertedString))
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка при записи в файл: %v", err), http.StatusInternalServerError)
		os.Remove(fileName) //delete broken file
		return
	}

	//gived back result convertion string to client
	response := map[string]string{
		"original":  inputString,
		"converted": convertedString,
		"filename":  fileName,
	}

	jsonResponse, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Ошибка при сериализации JSON", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonResponse)
}
