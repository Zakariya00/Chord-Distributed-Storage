package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httputil"
	"os"
)

func postSender(address string, fileName string) {
	uri := "http://" + address

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error on opening file:", err)
		return
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	fw, err := writer.CreateFormFile("myFile", fileName)
	if err != nil {
		fmt.Println("Error on writing to form:", err)
		return
	}
	defer writer.Close()

	_, err = io.Copy(fw, file)
	if err != nil {
		fmt.Println("Failed to copy file for sending:", err)
		return
	}
	writer.Close()

	response, err := http.Post(uri, writer.FormDataContentType(), body)
	if err != nil {
		fmt.Println("Failed to send Post:", err)
	}

	res, err := httputil.DumpResponse(response, true)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(string(res))
}
