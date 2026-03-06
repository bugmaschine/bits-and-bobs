package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Settings
var (
	sleepTime = 125 * time.Millisecond
	animeSlug = ""
)

var (
	baseUrl  = "https://danke.moe"
	infoUrl  = baseUrl + "/api/series/%s"
	dlUrl    = baseUrl + "/api/download_chapter/%s/%s/"
	fileName = "%s.zip"
	dlFolder = "downloads/%s/"
)

func main() {
	// yes, i know flags exist.
	if len(os.Args) < 2 {
		println(fmt.Sprintf("Usage: %s <anime-slug>", os.Args[0]))
		return
	}
	animeSlug = os.Args[1]
	println("dfsload")
	println(fmt.Sprintf("animeSlug: %s", animeSlug))
	infoUrl = fmt.Sprintf(infoUrl, animeSlug)
	dlFolder = fmt.Sprintf(dlFolder, animeSlug)
	println(infoUrl)
	manga := getAnimeInfo()
	for chapterID, chapter := range manga.Chapters {
		fmt.Println("Chapter:", chapterID, chapter.Title)

		if isOnDisk(chapterID) {
			println("Chapter " + chapterID + " is already on disk, skipping download")
			continue
		} else {
			downloadChapter(chapterID)
		}

		fmt.Println("Sleeping...")
		time.Sleep(sleepTime)
	}
	fmt.Println("Done ;)")
}

func downloadChapter(chapterID string) {
	downloadUrl := fmt.Sprintf(dlUrl, animeSlug, strings.ReplaceAll(chapterID, ".", "-"))
	println("Downloading chapter from " + downloadUrl)

	if _, err := os.Stat(dlFolder); err != nil {
		println("Download folder does not exist, creating it")
		err := os.MkdirAll(dlFolder, os.ModePerm)
		if err != nil {
			println("Error creating download folder: " + err.Error())
			return
		}
	}

	response, err := http.Get(downloadUrl)
	if err != nil {
		println("Error downloading chapter: " + err.Error())
		return
	}
	defer response.Body.Close()

	out, err := os.Create(dlFolder + fmt.Sprintf(fileName, chapterID))
	if err != nil {
		println("Error creating file: " + err.Error())
		return
	}
	defer out.Close()

	_, err = out.ReadFrom(response.Body)
	if err != nil {
		println("Error writing to file: " + err.Error())
		return
	}
}

func isOnDisk(chapterID string) bool {
	if _, err := os.Stat(dlFolder + fmt.Sprintf(fileName, chapterID)); err == nil {
		return true
	}
	return false
}

func getAnimeInfo() Manga {
	println("Getting anime info from " + infoUrl)

	response, err := http.Get(infoUrl)
	if err != nil {
		println("Error getting anime info: " + err.Error())
		return Manga{}
	}
	defer response.Body.Close()

	var manga Manga
	err2 := json.NewDecoder(response.Body).Decode(&manga)
	if err2 != nil {
		panic(err2)
	}

	return manga
}

type Manga struct {
	Slug          string             `json:"slug"`
	Title         string             `json:"title"`
	Description   string             `json:"description"`
	Author        string             `json:"author"`
	Artist        string             `json:"artist"`
	Groups        map[string]string  `json:"groups"`
	Cover         string             `json:"cover"`
	PreferredSort []string           `json:"preferred_sort"`
	Chapters      map[string]Chapter `json:"chapters"`
}

type Chapter struct {
	Volume      string              `json:"volume"`
	Title       string              `json:"title"`
	Folder      string              `json:"folder"`
	IsPublic    bool                `json:"is_public"`
	Groups      map[string][]string `json:"groups"`
	ReleaseDate map[string]int64    `json:"release_date"`
}
