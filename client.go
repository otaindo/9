package main

import (
 "bufio"
 "fmt"
 "net"
 "os"
)

func main() {
 // Подключение к серверу [cite: 9]
 conn, err := net.Dial("tcp", "127.0.0.1:8080")
 if err != nil {
  fmt.Println("Ошибка подключения:", err)
  return
 }
 defer conn.Close()

 // Канал для вывода сообщений на экран (ёмкость 5) [cite: 10]
 displayChan := make(chan string, 5)

 // Горутина для вывода текста из канала на экран [cite: 10]
 go func() {
  for msg := range displayChan {
   fmt.Println(msg)
  }
 }()

 // Горутина для получения сообщений от сервера [cite: 9]
 go func() {
  scanner := bufio.NewScanner(conn)
  for scanner.Scan() {
   displayChan <- scanner.Text()
  }
 }()

 // Ввод имени пользователя
 fmt.Print("Введите ваше имя: ")
 nameScanner := bufio.NewScanner(os.Stdin)
 nameScanner.Scan()
 username := nameScanner.Text()

 // Основной цикл для ввода сообщений [cite: 9]
 fmt.Printf("Привет, %s! Можно писать сообщения...\n", username)
 scanner := bufio.NewScanner(os.Stdin)
 for scanner.Scan() {
  msg := scanner.Text()
  if msg != "" {
   fmt.Fprintf(conn, "[%s]: %s\n", username, msg)
  }
 }
}
