package handlers

import (
	"fmt"
	"time"

	// "io"
	"log"
	"strings"
	"teching_platform/api/db"
	"teching_platform/models"

	"teching_platform/services/files"

	"github.com/gofiber/fiber/v2"
)

func UploadFile(c *fiber.Ctx) error {
	material := models.Material{}
	// fmt.Println(material)
	var fileTypeFolder string
	urlchan := make(chan string)

	fileHeader, err := c.FormFile("file")
	file, _ := fileHeader.Open()
	if err != nil {
		fmt.Println(err)
		panic(err)
	}

	err = c.BodyParser(&material)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}

	if err != nil {
		fmt.Println(err)
		return c.SendStatus(500)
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

	if err != nil {
		return c.Status(500).JSON(&fiber.Map{"error": err})
	}

	// <-urlchan
	material.Src = <-urlchan

	err = db.GormDB.Create(&material).Error
	if err != nil {
		fmt.Println(err)
		return err
	}
	// fmt.Println(material)
	return c.Status(201).JSON(material)
}

func GetMaterialList(c *fiber.Ctx) error {
	// owner, err := strconv.Atoi(c.Get("owner"))
	// if err != nil {
	// }
	// filter := map[string]string{}
	materialList := []models.Material{}
	queries := c.Request().URI().QueryArgs()
	// fmt.Println(c.Query("owner"))
	log.Println(queries)
	// for key, v := range queries {
	// 	filetr[key] = v[0]
	// }
	db.GormDB.Model(&materialList).Preload("Owner").Preload("Organization").Where(queries).Find(&materialList)
	return c.Status(200).JSON(materialList)
}

func GetMaterial(c *fiber.Ctx) error {
	filter := map[string]string{}
	queries := c.Context().QueryArgs().QueryString()
	log.Println(filter)
	log.Println(queries)
	// for key, v := range queries {
	// 	filetr[key] = v[0]
	// }
	return c.Status(200).SendFile("/")
}

func UpdateMaterial(c *fiber.Ctx) error {
	id := c.Params("id")
	material := models.Material{}
	if err := c.BodyParser(&material); err != nil {
		fmt.Println(err)
		return c.Status(400).SendString(err.Error())
	}
	err := db.GormDB.Model(&material).Where("id", id).Updates(&material).Error
	if err != nil {
		fmt.Println(err)
		return c.Status(400).JSON("")
	}
	return c.Status(200).JSON(material)
}
