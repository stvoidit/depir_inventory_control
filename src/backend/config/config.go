package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"

	"encoding/json"
)

// Config - ...
type Config struct {
	Debug           bool `json:"debug"`
	DefaultExecotor struct {
		UserID    uint64 `json:"userID"`
		UserEmail string `json:"userEmail"`
	} `json:"defaultExecutor"`
	DB struct {
		Host        string   `json:"host"`
		Port        string   `json:"port"`
		Login       string   `json:"login"`
		Password    string   `json:"password"`
		Departments []uint64 `json:"departments"`
	} `json:"db"`
	Srv struct {
		Domain      string `json:"domain"`
		Address     string `json:"address"`
		Secret      string `json:"secret"`
		ContactsAPI string `json:"contactsAPI"`
	} `json:"srv"`
	Megaplan struct {
		Domain             string `json:"domain"`
		UUID               string `json:"uuid"`
		Token              string `json:"token"`
		InsecureSkipVerify bool   `json:"insecure"`
	} `json:"megaplan"`
	SMTP struct {
		Server     string   `json:"server"`
		Login      string   `json:"login"`
		Password   string   `json:"password"`
		Developers []string `json:"developers"`
	}
	TGBOT struct {
		Name     string `json:"name"`
		TokenAPI string `json:"token"`
	} `json:"tgbot"`
}

// generateValidSecretKey - генерация валидного 32 битного ключа для шифрования куков
func (cnf *Config) generateValidSecretKey() {
	var buff = make([]byte, 16)
	rand.Read(buff)
	cnf.Srv.Secret = hex.EncodeToString(buff)
	log.Println("create new secret key:", cnf.Srv.Secret)
}

func (cnf Config) setEnvs() {
	os.Setenv("MPDOMAIN", cnf.Megaplan.Domain)
	os.Setenv("APPUUID", cnf.Megaplan.UUID)
}

// LoadConfig - ...
func LoadConfig(file io.Reader) (cnf *Config, err error) {
	cnf = new(Config)
	err = json.NewDecoder(file).Decode(cnf)
	if cnf.Srv.Domain == "" {
		cnf.Srv.Domain = "localhost"
	}
	if cnf.Srv.Address == "" {
		cnf.Srv.Address = "0.0.0.0:8080"
	}
	if cnf.Srv.Secret == "" {
		cnf.generateValidSecretKey()
	} else {
		if len(cnf.Srv.Secret) != 32 {
			panic("Длина секретного ключа должна быть 32 байта")
		}
	}
	cnf.setEnvs()
	return
}

// LoadConfigFromFile - ...
func LoadConfigFromFile(filename string) (cnf *Config, err error) {
	file, err := os.Open(filename)
	if err != nil {
		createDefaultConfig()
		return nil, fmt.Errorf("файл конфигурации не найден: %w, сгенерирован шаблон файла конфигурации \"config_example.json\"", err)
	}
	defer file.Close()
	return LoadConfig(file)
}

func createDefaultConfig() {
	w, err := os.Create("config_example.json")
	if err != nil {
		panic(err)
	}
	defer w.Close()
	var cnf = new(Config)
	cnf.generateValidSecretKey()
	cnf.Srv.Address = "0.0.0.0:8080"
	e := json.NewEncoder(w)
	e.SetIndent("", "\t")
	e.Encode(cnf)
}
