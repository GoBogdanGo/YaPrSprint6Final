package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// хендлер рас
func Index(res http.ResponseWriter, req *http.Request) {
	data, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(res, "невозможно прочитать файл", http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusOK)
	res.Write(data)
}

// хендлер двас
func Upload(res http.ResponseWriter, req *http.Request) {
	// получаем файл из формы, поле почему-то называется "myFile" в index.html, 20 минут на поиск ошибки))
	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "не удалось получить файл из формы", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// читаем файл
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, "не удалось прочитать файл", http.StatusInternalServerError)
		return
	}
	// конвертируем данные
	result, err := service.Convert(string(data))
	if err != nil {
		http.Error(res, "ошибка конвертации", http.StatusInternalServerError)
		return
	}
	// создаём локальный файл "перевода"
	ext := filepath.Ext(header.Filename)
	name := time.Now().UTC().Format("20060102150405") + ext

	out, err := os.Create(name)
	if err != nil {
		http.Error(res, "не удалось создать файл результата", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	_, err = out.Write([]byte(result))
	if err != nil {
		http.Error(res, "не удалось записать файл результата", http.StatusInternalServerError)
		return
	}

	// отправляем файл
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(result))
}
