package main

import (
 "bufio"
 "bytes"
 "fmt"
 "io"
 "net/http"
 "os"
 "time"
)

func main() {
 // Канал для вывода сообщений на экран клиента (емкость 5 по заданию)
 displayChan := make(chan string, 5)

 // Горутина для вывода на экран
 go func() {
  for msg := range displayChan {
   fmt.Print(msg)
  }
 }()

 // Горутина для получения обновлений от сервера
 go func() {
  for {
   resp, err := http.Get("http://localhost:8080/")
   if err == nil {
    body, _ := io.ReadAll(resp.Body)
    if len(body) > 0 {
     displayChan <- string(body)
    }
    resp.Body.Close()
   }
   time.Sleep(3 * time.Second) // Проверка обновлений каждые 3 сек
  }
 }()

 // Чтение ввода пользователя
 scanner := bufio.NewScanner(os.Stdin)
 fmt.Println("Введите сообщение:")
 for scanner.Scan() {
  text := scanner.Text()
  // Отправка на сервер
  http.Post("http://localhost:8080/", "text/plain", bytes.NewBufferString(text))
 }
}
