package worker

import (
	"fmt"
	"log"
	"net"
	"os"

	"distgrep/internal/grep"
	pb "distgrep/proto"

	"google.golang.org/grpc"
)

// GrepWorker реализует GrepServiceServer
type GrepWorker struct {
	pb.UnimplementedGrepServiceServer
}

// Search вызывается мастером по сети
func (s *GrepWorker) Search(req *pb.GrepRequest, stream pb.GrepService_SearchServer) error {

	// 1. Конвертируем gRPC-запрос в наши внутренние Options
	opts := &grep.Options{
		Pattern:    req.Pattern,
		IgnoreCase: req.IgnoreCase,
		Invert:     req.Invert,
		Fixed:      req.Fixed,
		LineNum:    req.LineNum,
		After:      int(req.After),
		Before:     int(req.Before),
		Count:      req.CountOnly,
	}

	// 2. Инициализируем ядро поиска
	core, err := grep.NewCore(opts)
	if err != nil {
		return fmt.Errorf("ошибка инициализации core: %v", err)
	}

	// 3. Открываем файл
	file, err := os.Open(req.Filename)
	if err != nil {
		return fmt.Errorf("не удалось открыть файл %s: %v", req.Filename, err)
	}
	defer file.Close()

	// 4. Создаем канал для результатов
	results := make(chan grep.Result)

	// 5. Запускаем поиск в отдельной горутине
	// Используем контекст стрима: если мастер разорвет соединение, поиск прекратится
	go func() {
		err = core.Execute(stream.Context(), file, results)
		if err != nil {
			log.Printf("Ошибка при выполнении поиска: %v", err)
		}
	}()

	// 6. Читаем из канала и отправляем в gRPC стрим
	for res := range results {
		resp := &pb.GrepResponse{
			Line:       res.Line,
			LineNumber: int64(res.LineNum),
			IsMatch:    res.IsMatch,
		}
		if err = stream.Send(resp); err != nil {
			return err // Ошибка сети, прекращаем работу
		}
	}

	return nil
}

// RunServer запускает gRPC сервер на указанном порту
func RunServer(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterGrepServiceServer(s, &GrepWorker{})

	log.Printf("Worker server started on port %s", port)
	return s.Serve(lis)
}
