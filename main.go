package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/NicoNex/echotron/v3"
)

type FileRecord struct {
	Filename string `json:"filename"`
	FileID   string `json:"file_id"`
}

type Config struct {
	Token  string       `json:"token"`
	ChatID int64        `json:"chat_id"`
	Files  []FileRecord `json:"files"`
}

func main() {
	// Запрашиваем токен бота
	var token string
	fmt.Print("Введите токен бота: ")
	fmt.Scanln(&token)

	// Запрашиваем ChatID
	var chatID int64
	fmt.Print("Введите ChatID: ")
	fmt.Scanln(&chatID)

	// Загружаем или создаем конфигурацию
	config := loadConfig("stickers.json")
	config.Token = token
	config.ChatID = chatID

	// Ищем все .tgs файлы
	tgsFiles, err := findTGSFiles("./stickers/.")
	if err != nil {
		fmt.Printf("Ошибка поиска файлов: %v\n", err)
		return
	}

	fmt.Printf("Найдено %d .tgs файлов\n", len(tgsFiles))

	// Фильтруем файлы, которых нет в конфигурации
	filesToSend := filterNewFiles(tgsFiles, config.Files)
	fmt.Printf("Файлов для отправки: %d\n", len(filesToSend))

	if len(filesToSend) == 0 {
		fmt.Println("Нет новых файлов для отправки")
		return
	}

	// Создаем API клиент
	api := echotron.NewAPI(token)

	// Отправляем файлы
	for _, filename := range filesToSend {
		fmt.Printf("Отправка файла: %s\n", filename)
		
		fileID, err := sendTGSFile(api, filename, chatID)
		if err != nil {
			fmt.Printf("Ошибка отправки файла %s: %v\n", filename, err)
			continue
		}

		// Сохраняем file_id в конфигурацию
		config.Files = append(config.Files, FileRecord{
			Filename: filename,
			FileID:   fileID,
		})

		fmt.Printf("✓ Файл отправлен: %s -> %s\n", filename, fileID)
	}

	// Сохраняем обновленную конфигурацию
	if err := saveConfig("stickers.json", config); err != nil {
		fmt.Printf("Ошибка сохранения конфигурации: %v\n", err)
		return
	}

	fmt.Println("Все файлы успешно отправлены и сохранены!")
}

func loadConfig(filename string) Config {
	config := Config{
		Files: make([]FileRecord, 0),
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("Конфигурационный файл не найден, создается новый")
			return config
		}
		fmt.Printf("Ошибка чтения конфигурации: %v\n", err)
		return config
	}

	if err := json.Unmarshal(data, &config); err != nil {
		fmt.Printf("Ошибка парсинга конфигурации: %v\n", err)
	}

	return config
}

func saveConfig(filename string, config Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func findTGSFiles(root string) ([]string, error) {
	var files []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".tgs") {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func filterNewFiles(allFiles []string, existingRecords []FileRecord) []string {
	existingMap := make(map[string]bool)
	for _, record := range existingRecords {
		existingMap[record.Filename] = true
	}

	var newFiles []string
	for _, file := range allFiles {
		if !existingMap[file] {
			newFiles = append(newFiles, file)
		}
	}

	return newFiles
}

func sendTGSFile(api echotron.API, filename string, chatID int64) (string, error) {
	sticker := echotron.NewInputFilePath(filename)

	message, err := api.SendDocument(sticker, chatID, nil)
	if err != nil {
		return "", err
	}

	var savedFileID string
	if message.Result != nil && message.Result.Document != nil {
		savedFileID = message.Result.Document.FileID
		fmt.Printf("Saved File ID (Document): %s\n", savedFileID)
	}

	if savedFileID == "" && message.Result != nil && message.Result.Sticker != nil {
		savedFileID = message.Result.Sticker.FileID
		fmt.Printf("Saved File ID (Sticker): %s\n", savedFileID)
	}

	if savedFileID == "" {
		return "", fmt.Errorf("не удалось получить file_id")
	}

	return savedFileID, nil
}