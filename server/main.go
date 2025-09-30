package main

import (
	"log"
	"math/rand"
	"net"
	"time"
)

const addr = "0.0.0.0:12345"
const proto = "tcp4"

func main() {
	// Инициализация генератора случайных чисел
	rand.Seed(time.Now().UnixNano())

	// Слушаем порт
	listener, err := net.Listen(proto, addr)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close() // Важно закрыть listener при выходе

	log.Printf("Сервер запущен на %s", addr)

	for {
		// Принимаем новое соединение
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Ошибка при принятии соединения: %v", err)
			continue // Продолжаем работать, а не завершаем программу
		}

		log.Printf("Новое соединение от %s", conn.RemoteAddr())

		// Обрабатываем каждое соединение в отдельной горутине
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close() // Важно закрыть соединение при выходе из функции

	// Список Go-поговорок
	proverbs := []string{
		"Don't communicate by sharing memory, share memory by communicating.",
		"Concurrency is not parallelism.",
		"Channels orchestrate; mutexes serialize.",
		"The bigger the interface, the weaker the abstraction.",
		"Make the zero value useful.",
		"interface{} says nothing.",
		"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.",
		"A little copying is better than a little dependency.",
		"Syscall must always be guarded with build tags.",
		"Cgo must always be guarded with build tags.",
		"Cgo is not Go.",
		"With the unsafe package there are no guarantees.",
		"Clear is better than clever.",
		"Reflection is never clear.",
		"Errors are values.",
		"Don't just check errors, handle them gracefully.",
		"Design the architecture, name the components, document the details.",
		"Documentation is for users.",
		"Don't panic.",
	}

	// Создаем тикер, который срабатывает каждые 3 секунды
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop() // Останавливаем тикер при выходе

	for {
		select {
		case <-ticker.C:
			// Выбираем случайную поговорку
			randomIndex := rand.Intn(len(proverbs))
			proverb := proverbs[randomIndex] + "\n"

			// Отправляем поговорку клиенту
			_, err := conn.Write([]byte(proverb))
			if err != nil {
				log.Printf("Ошибка отправки данных клиенту %s: %v", conn.RemoteAddr(), err)
				return // Выходим из функции при ошибке записи
			}

			log.Printf("Отправлена поговорка клиенту %s", conn.RemoteAddr())
		}
	}
}
