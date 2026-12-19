package hw06pipelineexecution

type (
	In  = <-chan interface{}
	Out = In
	Bi  = chan interface{}
)

type Stage func(in In) (out Out)

// ExecutePipeline соединяет этапы обработки и возвращает канал с результатами.
// Чтобы остановить обработку, закройте done и прекратите отправку данных в in.
func ExecutePipeline(in In, done In, stages ...Stage) Out {
	for i, stage := range stages {
		in = stage(forward(in, done, i > 0))
	}

	return forward(in, done, len(stages) > 0)
}

// forward передаёт значения из входного канала в выходной.
// При отмене сначала закрывает выходной канал, затем дочитывает результаты
// внутреннего этапа, чтобы тот не завис при отправке. Исходный канал остаётся у вызывающего кода.
func forward(in, done In, internal bool) Out {
	out := make(Bi)
	go func() {
		defer func() {
			close(out)

			if internal {
				for range in {
					continue
					// После отмены оставшиеся результаты не нужны.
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
				default:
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
