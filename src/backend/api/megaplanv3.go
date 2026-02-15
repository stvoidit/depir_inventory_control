package api

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"runtime"
	"strings"
	"time"

	"encoding/json"
)

const iso8601 = `2006-01-02T15:04:05-07:00`

var version = runtime.Version()

// Params - alias
type Params map[string]interface{}

// ContentType - базовые типы v3 мегаплан
type ContentType string

// типы сущностей
const (
	TypeDateTime     ContentType = "DateTime"     // string
	TypeDateOnly     ContentType = "DateOnly"     // object
	TypeShiftDate    ContentType = "ShiftDate"    // object
	TypeDateInterval ContentType = "DateInterval" // интервал
	TypeTask         ContentType = "Task"         // Задача
	TypeProject      ContentType = "Project"      // Проект
	TypeDeal         ContentType = "Deal"         // Сделка
	TypeEmployee     ContentType = "Employee"     // Сотрудник
	TypeProgram      ContentType = "Program"      // Схема сделки
	TypeProgramState ContentType = "ProgramState" // Статус сделки
	TypeProgramRole  ContentType = "ProgramRole"  // Роль в сделке
	TypeComment      ContentType = "Comment"      // Комментарий
	TypeFile         ContentType = "File"         // Файл
	TypeGroup        ContentType = "Group"        // Группа
	TypeDepartment   ContentType = "Department"   // Департамент
	TypeTag          ContentType = "Tag"          // Тэг
)

// Endpoint = path to query API
type Endpoint string

// список endpoints
const (
	EndpointEmployee   Endpoint = "/api/v3/employee"
	EndpointPosition   Endpoint = "/api/v3/position"
	EndpointGroup      Endpoint = "/api/v3/group"
	EndpointDepartment Endpoint = "/api/v3/department"
	EndpointDeal       Endpoint = "/api/v3/deal"
	EndpointProgram    Endpoint = "/api/v3/program"
	EndpointTask       Endpoint = "/api/v3/task"
	EndpointProject    Endpoint = "/api/v3/project"
)

// NewClient - ...
func NewClient(domain, token string, InsecureSkipVerify bool) *ClientV3 {
	var client = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion:         tls.VersionTLS12,
				MaxVersion:         tls.VersionTLS13,
				Rand:               rand.Reader,
				Time:               time.Now,
				InsecureSkipVerify: InsecureSkipVerify,
			},
			DialContext: (&net.Dialer{
				Timeout:   time.Minute,
				KeepAlive: time.Minute,
			}).DialContext,
			TLSHandshakeTimeout: 15 * time.Second,
			MaxIdleConns:        0,
			MaxIdleConnsPerHost: runtime.NumCPU() * 100,
			IdleConnTimeout:     time.Minute,
			ForceAttemptHTTP2:   true,
			ReadBufferSize:      256 << 10,
			WriteBufferSize:     256 << 10,
		},
		Timeout: time.Minute,
	}
	var headers = make(http.Header)
	headers.Set("AUTHORIZATION", "Bearer "+token)
	headers.Set("User-Agent", version)
	return &ClientV3{
		client:         client,
		defaultHeaders: headers,
		domain:         domain,
	}
}

// ClientV3 - клиент
type ClientV3 struct {
	client         *http.Client
	domain         string
	enablegzip     bool
	defaultHeaders http.Header
}

// Domain - текущий домен МП
func (c ClientV3) Domain() string { return c.domain }

// Close - http.CloseIdleConnections
func (c *ClientV3) Close() { c.client.CloseIdleConnections() }

// EnableCompression - включить сжатие
func (c *ClientV3) EnableCompression(b bool) {
	if b {
		c.enablegzip = true
		c.defaultHeaders.Set("Accept-Encoding", "gzip")
	} else {
		c.enablegzip = false
		c.defaultHeaders.Del("Accept-Encoding")
	}
}

// Do - http.Do
func (c *ClientV3) Do(request *http.Request) (response *http.Response, err error) {
	request.Header = c.defaultHeaders
	response, err = c.client.Do(request)
	if err != nil {
		return response, err
	}
	err = unzipResponse(response)
	return
}

func unzipResponse(response *http.Response) (err error) {
	if response.Uncompressed {
		return nil
	}
	if response.Header.Get("Content-Encoding") == "gzip" {
		body, err := io.ReadAll(response.Body)
		if err != nil {
			return err
		}
		if err := response.Body.Close(); err != nil {
			return err
		}
		response.Body, err = gzip.NewReader(bytes.NewReader(body))
		return err
	}
	return err
}

// OptionFunc - опции для формирования тела запроса
type OptionFunc func(Params)

// SetEntityField - добавить поле с сущностью
func SetEntityField(field string, ct ContentType, value interface{}) (of OptionFunc) {
	switch ct {
	case TypeDateOnly:
		t, isTime := value.(time.Time)
		if !isTime {
			return func(p Params) {}
		}
		of = func(p Params) {
			p[field] = Params{
				"contentType": ct,
				"year":        t.Year(),
				"month":       t.Month() - 1,
				"day":         t.Day(),
			}
		}
	case TypeDateTime:
		t, isTime := value.(time.Time)
		if !isTime {
			return func(p Params) {}
		}
		of = func(p Params) {
			p[field] = Params{
				"contentType": ct,
				"value":       t.Format(iso8601),
			}
		}
	case TypeDateInterval:
		switch v := value.(type) {
		case uint64:
			of = func(p Params) {
				p[field] = Params{
					"contentType": ct,
					"value":       v / 1000,
				}
			}
		case time.Time:
			of = func(p Params) {
				p[field] = Params{
					"contentType": ct,
					"value":       v.Second(),
				}
			}
		}
	default:
		of = func(p Params) {
			p[field] = Params{
				"contentType": ct,
				"id":          value,
			}
		}
	}
	return
}

// SetEntityArray - добавление массива сущностей в поле (например список аудиторов)
func SetEntityArray(field string, ents ...OptionFunc) OptionFunc {
	return func(p Params) {
		if len(ents) == 0 {
			return
		}
		var arr = make([]interface{}, len(ents))
		var tmpParams = make(Params)
		for i, ent := range ents {
			ent(tmpParams)
			arr[i] = tmpParams[field]
		}
		p[field] = arr
	}
}

// SetRawField - добавить поле с простым типом значения (string, int, etc.)
func SetRawField(field string, value interface{}) OptionFunc {
	return func(p Params) {
		p[field] = value
	}
}

// UploadFiles - загрузка файла, в ответ приходит список из объектов,
// которые могут быть переданы в json запросе как сущности File для содания вложения
func (c *ClientV3) UploadFiles(files ...UploadFile) (attachments []Attachment, err error) {
	if len(files) == 0 {
		return nil, nil
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, file := range files {
		fw, err := mw.CreateFormFile("files[]", file.Filename)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(fw, file.R); err != nil {
			return nil, err
		}
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, c.domain, &buf)
	req.Header.Add("Content-Type", mw.FormDataContentType())
	req.URL.Path = "/api/file"
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var ats metaAttachments
	if err := json.NewDecoder(resp.Body).Decode(&ats); err != nil {
		return nil, err
	}
	return ats.Data, ats.Error()
}

// UploadFile - файл для загрузки
type UploadFile struct {
	Filename string
	R        io.Reader
}

// Attachment - вложение
type Attachment struct {
	ContentType string `json:"contentType"`
	ID          string `json:"id"`
}

type metaAttachments struct {
	MetaInfo `json:"meta"`
	Data     []Attachment `json:"data"`
}

// MetaInfo - meta из ответа API
type MetaInfo struct {
	Status uint64 `json:"status"`
	Errors []struct {
		Fields  interface{} `json:"field"`
		Message interface{} `json:"message"`
	} `json:"errors"`
}

// Error - если была ошибка, переданная в meta, то вернется ошибка с описание мегаплана, если нет, то вернется nil
func (m MetaInfo) Error() (err error) {
	if len(m.Errors) > 0 {
		var errorsStr = make([]string, len(m.Errors))
		for i := range m.Errors {
			errorsStr[i] = fmt.Sprintf("FIELD: %v MESSAGE: %v", m.Errors[i].Fields, m.Errors[i].Message)
		}
		err = errors.New(strings.Join(errorsStr, "\n"))
	}
	return
}

// CreateTask - создать задачу
func (c ClientV3) CreateTask(ownerID, responsibleID uint64, title string, opts ...OptionFunc) (*http.Response, error) {
	var params = make(Params)
	params["isUrgent"] = false
	params["isTemplate"] = false
	SetEntityField("owner", TypeEmployee, ownerID)(params)
	SetEntityField("responsible", TypeEmployee, responsibleID)(params)
	SetRawField("name", title)(params)
	for _, opt := range opts {
		if opt != nil {
			opt(params)
		}
	}
	body, err := json.Marshal(&params)
	if err != nil {
		return nil, err
	}
	fmt.Println(string(body))
	req, err := http.NewRequest(http.MethodPost, c.domain, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.URL.Path = string(EndpointTask)
	return c.Do(req)
}

// DeleteTask - удалить задачу
func (c ClientV3) DeleteTask(taskID uint64) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/v3/task/%d", c.domain, taskID), nil)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}

// UpdateTask - обновить задачу
func (c ClientV3) UpdateTask(taskID uint64, opts ...OptionFunc) (*http.Response, error) {
	var params = make(Params)
	params["id"] = taskID
	for _, opt := range opts {
		if opt != nil {
			opt(params)
		}
	}
	body, err := json.Marshal(&params)
	if err != nil {
		return nil, err
	}
	fmt.Println(string(body))
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/v3/task/%d", c.domain, taskID), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}
