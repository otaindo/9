package main

import (
 "bufio"
 "fmt"
 "net"
 "sync"
)

// Глобальные переменные для управления клиентами
var (
 clients   = make(map[net.Conn]bool)
 broadcast = make(chan string)
 mutex     = &sync.Mutex{}
)

func main() {
 // 1. Сервер принимает соединения от клиента [cite: 5]
 listener, err := net.Listen("tcp", "127.0.0.1:8080")
 if err != nil {
  fmt.Println("Ошибка запуска:", err)
  return
 }
 defer listener.Close()

 // 2. Вывод сообщений через канал с ёмкостью 10 
 logChan := make(chan string, 10)
 go func() {
  for msg := range logChan {
   fmt.Println(msg)
  }
 }()

 // 3. Горутина для рассылки сообщений всем клиентам 
 go func() {
  for msg := range broadcast {
   logChan <- msg // Вывод на экран сервера [cite: 5]
   mutex.Lock()
   for client := range clients {
    fmt.Fprintln(client, msg)
   }
   mutex.Unlock()
  }
 }()

 logChan <- "Сервер запущен. Ожидание подключений..."

 for {
  conn, err := listener.Accept()
  if err != nil {
   continue
  }

  mutex.Lock()
  clients[conn] = true
  mutex.Unlock()

  // 4. Каждое подключение обрабатывается отдельной горутиной 
  go handleClient(conn)
 }
}

func handleClient(conn net.Conn) {
 defer conn.Close()
 scanner := bufio.NewScanner(conn)
 for scanner.Scan() {
  // Полученные сообщения пересылаются всем 
  broadcast <- scanner.Text()
 }

 mutex.Lock()
 delete(clients, conn)
 mutex.Unlock()
}
