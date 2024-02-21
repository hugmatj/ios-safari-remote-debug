package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/PuerkitoBio/goquery"

	cp "github.com/otiai10/copy"
)

func init() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
}

type DebuggerBuildData struct {
	IosVersions []string `json:"iosVersions"`
}

func Build(cloneDir string, outputDir string) error {
	loadFilesTime := time.Now()

	baseDir := fmt.Sprintf("%s/Source/WebInspectorUI/UserInterface", cloneDir)

	file, err := os.Open(fmt.Sprintf("%s/Main.html", baseDir))
	if err != nil {
		return err
	}
	defer file.Close()
	doc, err := goquery.NewDocumentFromReader(file)
	if err != nil {
		return err
	}

	additionsDir := fmt.Sprintf("%s/WebKitAdditions/WebInspectorUI", baseDir)
	cp.Copy("injectedCode/WebInspectorUIAdditions.css", fmt.Sprintf("%s/WebInspectorUIAdditions.css", additionsDir))
	cp.Copy("injectedCode/WebInspectorUIAdditions.js", fmt.Sprintf("%s/WebInspectorUIAdditions.js", additionsDir))

	log.Debug().TimeDiff("loadFiles", time.Now(), loadFilesTime).Send()
	getRelevantFilesTime := time.Now()

	cssFiles := make([]string, 0)
	doc.Find("link[rel=\"stylesheet\"][href]").Remove().Each(func(i int, s *goquery.Selection) {
		if value, ok := s.Attr("href"); ok {
			filePath := fmt.Sprintf("%s/%s", baseDir, value)
			cssFiles = append(cssFiles, filePath)
		}
	})

	jsFiles := make([]string, 0)
	doc.Find("script[src]").Remove().Each(func(i int, s *goquery.Selection) {
		if value, ok := s.Attr("src"); ok {
			filePath := fmt.Sprintf("%s/%s", baseDir, value)
			jsFiles = append(jsFiles, filePath)
		}
	})

	log.Debug().TimeDiff("getRelevantFiles", time.Now(), getRelevantFilesTime).Send()
	bundleTime := time.Now()

	cp.Copy("views", outputDir)
	os.Mkdir(fmt.Sprintf("%s/debug", outputDir), os.ModePerm)
	os.Mkdir(fmt.Sprintf("%s/debug/Lib", outputDir), os.ModePerm)
	os.Mkdir(fmt.Sprintf("%s/debug/Protocols", outputDir), os.ModePerm)

	var wg sync.WaitGroup
	wg.Add(1)
	var bundledCssFiles []string
	go func() {
		bundledCssFiles, err = bundleFiles(cssFiles, fmt.Sprintf("%s/debug/Lib/styles.css", outputDir))
		if err != nil {
			log.Fatal().Err(err).Msg("Could not write bundled CSS")
		}
		wg.Done()
	}()

	wg.Add(1)
	var bundledJsFiles []string
	go func() {
		bundledJsFiles, err = bundleFiles(jsFiles, fmt.Sprintf("%s/debug/Lib/app.js", outputDir))
		if err != nil {
			log.Fatal().Err(err).Msg("Could not write bundled JS")
		}
		wg.Done()
	}()

	iosVersionsDir := fmt.Sprintf("%s/Protocol/Legacy/iOS", baseDir)
	iosVersionsDirEntries, err := os.ReadDir(iosVersionsDir)
	if err != nil {
		return err
	}
	iosVersions := make([]string, len(iosVersionsDirEntries))
	for i, v := range iosVersionsDirEntries {
		iosVersion := v.Name()
		iosVersions[i] = iosVersion
		wg.Add(1)
		go func() {
			commandsFilePath := fmt.Sprintf("%s/%s/InspectorBackendCommands.js", iosVersionsDir, iosVersion)
			commandsFile, err := os.Open(commandsFilePath)
			if err != nil {
				log.Fatal().Err(err).Str("iosVersion", iosVersion).Msg("Could not open InspectorBackendCommands.js")
			}
			defer commandsFile.Close()
			minifiedFileBuffer := bytes.NewBuffer([]byte{})
			m.Minify("application/javascript", minifiedFileBuffer, commandsFile)
			err = os.WriteFile(fmt.Sprintf("%s/debug/Protocols/%s.js", outputDir, iosVersion), minifiedFileBuffer.Bytes(), os.ModePerm)
			if err != nil {
				log.Fatal().Err(err).Str("iosVersion", iosVersion).Msg("Could not minify InspectorBackendCommands.js")
			}
			wg.Done()
		}()
	}

	wg.Wait()

	log.Debug().TimeDiff("bundle", time.Now(), bundleTime).Send()

	links := ""
	for _, path := range bundledCssFiles {
		webPath := strings.TrimPrefix(path, fmt.Sprintf("%s/debug/", outputDir))
		links += fmt.Sprintf("<link rel=\"stylesheet\" href=\"/debug/%s\">", webPath)
	}
	for _, path := range bundledJsFiles {
		webPath := strings.TrimPrefix(path, fmt.Sprintf("%s/debug/", outputDir))
		links += fmt.Sprintf("<script src=\"/debug/%s\"></script>", webPath)
	}

	doc.Find("head").PrependHtml(links)

	node := doc.Contents()
	license := node.Nodes[0].Data

	newHtml, err := doc.Html()
	if err != nil {
		return err
	}

	minifiedIndex, err := m.Bytes("text/html", []byte(newHtml))
	if err != nil {
		return err
	}
	
	buildDataJson, err := json.Marshal(DebuggerBuildData{
		iosVersions,
	})
	os.WriteFile(fmt.Sprintf("%s/build.js", outputDir), append([]byte("window.__buildData = "), buildDataJson...), os.ModePerm)
	
	os.WriteFile(fmt.Sprintf("%s/debug/index.html", outputDir), []byte(fmt.Sprintf("<!--\n%s\n-->\n%s", license, minifiedIndex)), fs.ModePerm)
	os.Mkdir(fmt.Sprintf("%s/debug/Images", outputDir), os.ModePerm)
	cp.Copy(fmt.Sprintf("%s/Images", baseDir), fmt.Sprintf("%s/debug/Images", outputDir))
	return nil
}