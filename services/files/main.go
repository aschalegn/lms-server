package files

import (
	"context"
	"fmt"
	"mime/multipart"
	"os"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/joho/godotenv"
)

var (
	cld *cloudinary.Cloudinary
)

func UplaodToCloudinary(file multipart.File, fileName, folder string, ch chan<- string) (string, error) {
	ctx := context.Background()

	resp, err := cld.Upload.Upload(ctx, file, uploader.UploadParams{
		PublicID: fileName,
		Folder:   fmt.Sprintf("learning_smart/%s", folder),
	})
	if err != nil {
		// panic(err)
		return "", err
	}
	fmt.Printf("SecureURL %s", resp.SecureURL)
	ch <- resp.SecureURL
	return resp.SecureURL, nil
}

func init() {
	godotenv.Load()
	CLOUDINARY_API_KEY := os.Getenv("CLOUDINARY_API_KEY")
	CLOUDINARY_API_SECRET := os.Getenv("CLOUDINARY_API_SECRET")
	CLOUDINARY_CLOUD_NAME := os.Getenv("CLOUDINARY_CLOUD_NAME")

	newCld, err := cloudinary.NewFromParams(CLOUDINARY_CLOUD_NAME, CLOUDINARY_API_KEY, CLOUDINARY_API_SECRET)
	if err != nil {
		panic(err)
	}
	cld = newCld
}
