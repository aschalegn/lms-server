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
	media := models.Media{}
	// fmt.Println(media)
	var fileTypeFolder string
	urlchan := make(chan string)

	fileHeader, err := c.FormFile("file")
	file, _ := fileHeader.Open()
	if err != nil {
		fmt.Println(err)
		panic(err)
	}

	err = c.BodyParser(&media)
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
		media.Type = "video"
	case "wav":
		fileTypeFolder = "videos"
		media.Type = "video"
	case "mov":
		fileTypeFolder = "videos"
		media.Type = "video"
	case "pdf":
		fileTypeFolder = "pdfs"
		media.Type = "pdf"
	case "mkv":
		media.Type = "video"
	case "pressentation":
		fileTypeFolder = "pressentations"
		media.Type = "pressentations"
	case "png":
		fileTypeFolder = "images"
	case "jpeg":
		fileTypeFolder = "images"
	case "webp":
		fileTypeFolder = "images"
	default:
		media.Type = "image"
	}

	fileName := fmt.Sprintf("%s_%s", time.Now(), strings.Replace(fileHeader.Filename, " ", "_", -1))
	go files.UplaodToCloudinary(file, fileName, fileTypeFolder, urlchan)

	if err != nil {
		return c.Status(500).JSON(&fiber.Map{"error": err})
	}

	// <-urlchan
	media.Src = <-urlchan

	err = db.GormDB.Create(&media).Error
	if err != nil {
		fmt.Println(err)
		return err
	}
	// fmt.Println(media)
	return c.Status(201).JSON(media)
}

func GetMediaList(c *fiber.Ctx) error {
	// owner, err := strconv.Atoi(c.Get("owner"))
	// if err != nil {
	// }
	// filter := map[string]string{}
	mediaList := []models.Media{}
	queries := c.Request().URI().QueryArgs()
	// fmt.Println(c.Query("owner"))
	log.Println(queries)
	// for key, v := range queries {
	// 	filetr[key] = v[0]
	// }
	db.GormDB.Model(&mediaList).Preload("Owner").Preload("Organization").Where(queries).Find(&mediaList)
	return c.Status(200).JSON(mediaList)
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

func UpdateMedia(c *fiber.Ctx) error {
	id := c.Params("id")
	media := models.Media{}
	if err := c.BodyParser(&media); err != nil {
		fmt.Println(err)
		return c.Status(400).SendString(err.Error())
	}
	err := db.GormDB.Model(&media).Where("id", id).Updates(&media).Error
	if err != nil {
		fmt.Println(err)
		return c.Status(400).JSON("")
	}
	return c.Status(200).JSON(media)
}
