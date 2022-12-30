package handlers

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func UploadFile(c *fiber.Ctx) error {
	media := models.Media{}
	file, err := c.FormFile("file")

	if err != nil {
		panic(err)
	}
	// defer file
	var fileTypeFolder string
	strs := strings.Split(file.Filename, ".")
	switch strs[len(strs)-1] {
	case "mp4":
	case "wav":
		fileTypeFolder = "videos"
	case "pdf":
		fileTypeFolder = "pdfs"
	case "pressentation":
		fileTypeFolder = "pressentations"
	case "png":
	case "jpeg":
	case "webp":
		fileTypeFolder = "images"
	}

	dst, err := os.Create(fmt.Sprintf("uploads/%s/%s", fileTypeFolder, file.Filename))
	if err != nil {
		return c.SendStatus(500)
	}
	defer dst.Close()

	_, err = io.Copy(dst, &os.File{})
	if err != nil {
		return c.SendStatus(500)
	}
	media.Src = dst.Name()
	err = db.GormDB.Model(media).Create(dst).Error
	if err != nil {
		panic(err)
	}
	return c.Status(201).JSON("added succesfully")
}

func GetMedia(c *fiber.Ctx) error {
	filter := map[string]string{}
	queries := c.Context().QueryArgs().QueryString()
	log.Println(filter)
	log.Println(queries)
	// for key, v := range queries {
	// 	filetr[key] = v[0]
	// }
	return c.Status(200).SendFile("/")
}
