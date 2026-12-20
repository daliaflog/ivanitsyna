package hw06pipelineexecution

type (
	In  = <-chan interface{}
	Out = In
	Bi  = chan interface{}
)

type Stage func(in In) (out Out)

// ExecutePipeline соединяет этапы обработки и возвращает канал с результатами.
// Чтобы остановить обработку, закройте done и закройте in после последней отправки.
func ExecutePipeline(in In, done In, stages ...Stage) Out {
	for _, stage := range stages {
		in = stage(forward(in, done))
	}

	return forward(in, done)
}

// forward передаёт значения из входного канала в выходной.
// При отмене сразу закрывает выход и дочитывает вход до закрытия отправителем.
func forward(in, done In) Out {
	out := make(Bi)
	go func() {
		defer func() {
			close(out)
			if in != nil {
				for range in {
					// После отмены пропускаем оставшиеся значения.
					continue
				}
			}
		}()

		for {
			select {
			case <-done:
				return
			case v, ok := <-in:
				if !ok {
					return
				}

				select {
				case <-done:
					return
				case out <- v:
				}
			}
		}
	}()

	return out
}
