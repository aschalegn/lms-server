package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	"teching_platform/models"
	"teching_platform/services/files"
	"time"
)

func UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	material := models.Material{}
	var fileTypeFolder string
	urlchan := make(chan string)

	// Parse multipart form data (max 32MB)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		utils.SendErrorResponse(w, "Error parsing form data", http.StatusBadRequest)
		return
	}

	// Get the file
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Extract form data to populate the material object
	if err := populateMaterialFromForm(r, &material); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	strs := strings.Split(fileHeader.Filename, ".")
	switch strs[len(strs)-1] {
	case "mp4":
		fileTypeFolder = "videos"
		material.Type = "video"
	case "wav":
		fileTypeFolder = "videos"
		material.Type = "video"
	case "mov":
		fileTypeFolder = "videos"
		material.Type = "video"
	case "pdf":
		fileTypeFolder = "pdfs"
		material.Type = "pdf"
	case "mkv":
		material.Type = "video"
	case "pressentation":
		fileTypeFolder = "pressentations"
		material.Type = "pressentations"
	case "png":
		fileTypeFolder = "images"
	case "jpeg":
		fileTypeFolder = "images"
	case "webp":
		fileTypeFolder = "images"
	default:
		material.Type = "image"
	}

	fileName := fmt.Sprintf("%s_%s", time.Now(), strings.Replace(fileHeader.Filename, " ", "_", -1))
	go files.UplaodToCloudinary(file, fileName, fileTypeFolder, urlchan)

	material.Src = <-urlchan

	err = db.DB.Create(&material).Error
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, material)
}

// Helper function to populate material from form data
func populateMaterialFromForm(r *http.Request, material *models.Material) error {
	// Populate the material struct from form data
	// This is a simplified example and should be adapted based on your form structure

	// Add your form field parsing logic here

	return nil
}

func GetMaterialList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	materialList := []models.Material{}
	query := r.URL.Query()

	// Log the queries
	log.Println(query)

	// Convert query params to appropriate filter
	filter := make(map[string]interface{})
	for key, values := range query {
		if len(values) > 0 {
			filter[key] = values[0]
		}
	}

	db.DB.Model(&materialList).Preload("Owner").Preload("Organization").Where(filter).Find(&materialList)

	utils.SendOkResponse(w, materialList)
}

func GetMaterial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	filter := map[string]string{}
	query := r.URL.Query()

	// Convert query to string for logging
	queryString := query.Encode()

	log.Println(filter)
	log.Println(queryString)

	// In the original code this returns a file, but doesn't specify which file
	// Using a more generic approach
	http.ServeFile(w, r, "/")
}

func UpdateMaterial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different

	var material models.Material
	if err := json.NewDecoder(r.Body).Decode(&material); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.DB.Model(&material).Where("id", idStr).Updates(&material).Error
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, material)
}
