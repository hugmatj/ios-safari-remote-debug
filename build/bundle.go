package build

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/svg"
)

var m *minify.M

func init() {
	m = minify.New()
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("image/svg+xml", svg.Minify)
	m.AddFuncRegexp(regexp.MustCompile("^(application|text)/(x-)?(java|ecma)script$"), js.Minify)
}

func getHash(content []byte) string {
	hash := sha256.New()
	hash.Write(content)
	return fmt.Sprintf("%x", hash.Sum(nil))[0:8]
}

func bundleFiles(files []string, outputPath string) (bundledFiles []string, err error) {
	bundles := [][]byte{{}}
	extension := filepath.Ext(outputPath)
	mimetype := mime.TypeByExtension(extension)
	
	for _, filePath := range files {
		var file *os.File
		file, err = os.Open(filePath)
		if err != nil {
			log.Warn().Str("filePath", filePath).Err(err).Msg("Could not open file for bundling, skipping")
			err = nil
			continue
		}
		defer file.Close()
		minifiedFileBuffer := bytes.NewBuffer([]byte{})
		err = m.Minify(mimetype, minifiedFileBuffer, file)
		if err != nil {
			log.Fatal().Err(err).Str("filePath", filePath).Msg("Failed to minify file")
		}
		minifiedFileBytes := minifiedFileBuffer.Bytes()
		size := len(minifiedFileBytes)
		currentBundle := &bundles[len(bundles)-1]
		currentBundleLength := len(*currentBundle)
		if (currentBundleLength + size > 500_000) {
			bundles = append(bundles, minifiedFileBytes)
		} else {
			if extension == ".js" {
				*currentBundle = append(*currentBundle, byte(';'))
			}
			*currentBundle = append(*currentBundle, minifiedFileBytes...)
		}
	}
	for _, bundleContent := range bundles {
		var name string
		name, err = saveFileWithHash(outputPath, bundleContent)
		bundledFiles = append(bundledFiles, name)
	}
	return
}

func saveFileWithHash(filePath string, content []byte) (name string, err error) {
	extension := filepath.Ext(filePath)
	hash := getHash(content)
	name = fmt.Sprintf("%s_%s%s", strings.TrimSuffix(filePath, extension), hash, extension)
	err = os.WriteFile(name, content, os.ModePerm)
	return
}