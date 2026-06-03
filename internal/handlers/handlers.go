//Пакет handlers описывает хэндлеры для сервера.
package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)


//MainHandle возвращает index.html
func MainHandle(w http.ResponseWriter, r *http.Request) {

	htmlPage, err := os.ReadFile("index.html")

	if err != nil {
		return
	}

	w.Header().Set("Content-type", "text/html; charset=utf-8")

	w.Write(htmlPage)
}


//Upload получает файл из формы и читает его содержимое. Далее, если там находится
//код морзе, то хэндлер его переконвертирует в обычный текст, если же пришёл текст,
//то хэндлер его переведёт в морзе. После чего результат будет выведен в  ответе и сохранён в файл.
func Upload(w http.ResponseWriter, r *http.Request) {

	// data := make([]byte, 16)

	r.ParseMultipartForm(10 << 20)

	file, handlers, err := r.FormFile("myFile")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	defer file.Close()

	data, err := io.ReadAll(file)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	convertedData, err := service.ConvertMorse(data)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fileName := "convert_morse-" + time.Now().UTC().String() + filepath.Ext(handlers.Filename)

    newFile, err := os.Create(fileName)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

    defer newFile.Close()

	newFile.Write(convertedData)

	w.Header().Set("Content-type", "text/plain")

	w.Write(convertedData)
	
}



