package server

import (
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"

	"encoding/json"
)

const (
	headerContentType  = "Content-Type"
	headerCacheControl = "Cache-Control"
	noStore            = `no-store`
	applicationJSON    = "application/json"
	multipartFormData  = "multipart/form-data"
)

// Jsonify - отправка json response
func Jsonify(w http.ResponseWriter, i any, code int) {
	w.Header().Add(headerContentType, applicationJSON)
	w.Header().Add(headerCacheControl, noStore)
	w.WriteHeader(code)
	switch I := i.(type) {
	default:
		json.NewEncoder(w).Encode(i)
	case string:
		w.Write([]byte(I))
	case []byte:
		w.Write(I)
	case io.WriterTo:
		I.WriteTo(w)
	case error:
		log.Println("ERROR:", I.Error())
		json.NewEncoder(w).Encode(struct {
			Error string `json:"error"`
		}{Error: I.Error()})
	}
}

// JSONLoad - преобразование json в структуру
func JSONLoad(rc io.ReadCloser, i interface{}) error {
	defer rc.Close()
	return json.NewDecoder(rc).Decode(i)
}

// FileSystemSPA - обертка над fs.FileSystem для SPA приложения
func FileSystemSPA(dirname string) fs.FS { return &spaFS{os.DirFS(dirname)} }

type spaFS struct {
	hfs fs.FS
}

func (sfs spaFS) Open(name string) (fs.File, error) {
	if _, err := fs.Stat(sfs.hfs, name); err != nil && os.IsNotExist(err) {
		return sfs.hfs.Open("index.html")
	}
	return sfs.hfs.Open(name)
}
