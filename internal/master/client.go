package master

import (
	"context"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"distgrep/internal/grep"
	pb "distgrep/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// SearchCluster основная функция Мастера
func SearchCluster(addrs []string, opts grep.Options, filename string) error {
	// Общий канал для всех найденных строк
	results := make(chan string)

	// Контекст с таймаутом, чтобы Мастер не висел вечно, если воркеры упали
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	var successCount int32
	var mu sync.Mutex // для безопасного инкремента счетчика кворума

	// 1. Запускаем запросы ко всем воркерам параллельно
	for _, addr := range addrs {
		wg.Add(1)
		go func(address string) {
			defer wg.Done()

			// Подключаемся к воркеру
			conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				log.Printf("Ошибка создания клиента для %s: %v", address, err)
				return
			}
			defer func() { _ = conn.Close() }()

			client := pb.NewGrepServiceClient(conn)

			// Формируем запрос
			req := &pb.GrepRequest{
				Pattern:    opts.Pattern,
				IgnoreCase: opts.IgnoreCase,
				Invert:     opts.Invert,
				Fixed:      opts.Fixed,
				LineNum:    opts.LineNum,
				After:      int32(opts.After),
				Before:     int32(opts.Before),
				CountOnly:  opts.Count,
				Filename:   filename, // Воркер будет искать этот файл у СЕБЯ
			}

			stream, err := client.Search(ctx, req)
			if err != nil {
				log.Printf("Ошибка запроса к %s: %v", address, err)
				return
			}

			// Читаем поток ответов
			for {
				resp, err := stream.Recv()
				if err == io.EOF {
					// Воркер успешно закончил обработку
					mu.Lock()
					successCount++
					mu.Unlock()
					break
				}
				if err != nil {
					log.Printf("Ошибка получения данных от %s: %v", address, err)
					return
				}

				// Форматируем вывод
				var output string
				if opts.LineNum {
					output = fmt.Sprintf("[%s] %d:%s", address, resp.LineNumber, resp.Line)
				} else {
					output = fmt.Sprintf("[%s] %s", address, resp.Line)
				}

				results <- output
			}
		}(addr)
	}

	// Горутина для закрытия канала после завершения всех воркеров
	go func() {
		wg.Wait()
		close(results)
	}()

	// 2. Вывод результатов в реальном времени
	for res := range results {
		fmt.Println(res)
	}

	// 3. Проверка кворума
	needed := len(addrs)/2 + 1
	if int(successCount) < needed {
		return fmt.Errorf("кворум не достигнут: ответило %d из %d (нужно %d)", successCount, len(addrs), needed)
	}

	fmt.Printf("\n кворум достигнут (%d/%d) \n", successCount, len(addrs))
	return nil
}
