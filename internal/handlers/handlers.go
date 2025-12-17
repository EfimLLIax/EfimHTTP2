package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const htmlForm = `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <meta http-equiv="X-UA-Compatible" content="ie=edge" />
    <title>Document</title>
  </head>
  <body>
    <form
      enctype="multipart/form-data"
      action="http://localhost:8080/upload"
      method="post"
    >
      <input type="file" name="myFile" />
      <input type="submit" value="upload" />
    </form>
  </body>
</html> `

func Handle1(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "text/html; charset=utf-8")
	res.Write([]byte(htmlForm))
}

func Handle2(res http.ResponseWriter, req *http.Request) {

	// Upload file from an HTML form
	file, _, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	defer file.Close()

	// reading data from a file
	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	// convert data
	convertContent, err := service.ConvertToTextOrMorse(string(content))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	// creating a local file for recording
	serverFile, err := os.Create(time.Now().Format("2006-01-02 15.04.05"))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	defer serverFile.Close()

	// writing data to a created file
	_, err = serverFile.Write([]byte(convertContent))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	// returning the conversion result
	fmt.Fprint(res, convertContent)
}
