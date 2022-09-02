package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func UploadFile(w http.ResponseWriter, r *http.Request) {
	files, fileHeader, err := r.FormFile("file")
	if err != nil {
		panic(err)
	}
	defer files.Close()
	var fileTypeFolder string

	switch "type" {
	case "video":
		fileTypeFolder = "videos"
	case "pdf":
		fileTypeFolder = "pdfs"
	case "pressentation":
		fileTypeFolder = "pressentations"
	case "image":
		fileTypeFolder = "images"
	}

	dst, err := os.Create(fmt.Sprintf("uploads/%s/%s", fileTypeFolder, fileHeader.Filename))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	defer dst.Close()

	_, err = io.Copy(dst, files)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	fmt.Fprintf(w, "Upload successful")
}

func GetMedia(w http.ResponseWriter, r *http.Request) {
	filetr := map[string]string{}
	queries := r.URL.RawQuery
	log.Println(filetr)
	log.Println(queries)
	// for key, v := range queries {
	// 	filetr[key] = v[0]
	// }
}
