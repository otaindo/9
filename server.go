package main

import (
 "fmt"
 "io"
 "net/http"
 "sync"
)

// Структура для хранения данных сервера
type ChatServer struct {
 sync.Mutex
 messages []string
 logChan  chan string // Канал для вывода сообщений на экран сервера
}

func main() {
 // Инициализация сервера
 chat := &ChatServer{
  messages: make([]string, 0),
  logChan:  make(chan string, 10), // Емкость 10 по заданию
 }

 // Горутина №1: Вывод сообщений на экран (получает текст через канал)
 go func() {
  for msg := range chat.logChan {
   fmt.Printf("[SERVER LOG]: %s\n", msg)
  }
 }()

 // Обработчик HTTP запросов
 http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  // Каждое подключение (запрос) в net/http уже обрабатывается в отдельной горутине автоматически
  if r.Method == http.MethodPost {
   body, _ := io.ReadAll(r.Body)
   msg := string(body)

   chat.Lock()
   chat.messages = append(chat.messages, msg)
   chat.Unlock()

   // Отправляем сообщение в канал для вывода на экран
   chat.logChan <- msg
   fmt.Fprint(w, "OK")
  } else if r.Method == http.MethodGet {
   // Возвращаем все сообщения клиенту
   chat.Lock()
   for _, m := range chat.messages {
    fmt.Fprintln(w, m)
   }
   chat.Unlock()
  }
 })

 fmt.Println("Сервер запущен на :8080...")
 http.ListenAndServe(":8080", nil)
}
