# Project Agents

This file defines the agents available for this project.

- **Explore:** Specialized for rapid code navigation, searching, and understanding codebase structure and conventions.
- **Code:** General-purpose agent for implementing features, refactoring, and fixing bugs.
- **General:** General-purpose agent for complex, multi-step tasks, research, and project management.

## Структура проекта

Проект представляет собой классическую игру «Змейка» (Snake Game), реализованную на языке Go с использованием библиотеки двумерного геймдева **Ebitengine (ebiten/v2)**.

Основные компоненты проекта:
- `main.go` — единая точка входа и реализации всей логики игры.
- `go.mod` / `go.sum` — файлы конфигурации зависимостей Go.
- `README.md` — инструкции по сборке и запуску проекта.
- `snake.exe` — скомпилированный бинарный файл игры для Windows.

## Архитектура и технические правила

1. **Разделение логики и отрисовки**:
   - `Update()` отвечает за обработку пользовательского ввода и обновление игрового состояния.
   - `Draw()` отвечает за рендеринг игровых элементов и интерфейса пользователя (счет, экраны паузы и окончания игры).
   - `Layout()` задает логическое разрешение экрана (640x480).

2. **Конкурентность и игровой цикл (Go-way)**:
   - Взаимодействие игрового цикла и игрового времени построено на каналах (`chan struct{}`).
   - Вызывается фоновая горутина с таймером (`time.NewTicker`), отправляющая «пульс» игры с фиксированной частотой (каждые 150 мс) в неблокирующий канал `tickChan`.
   - Это гарантирует независимость скорости движения змейки от частоты кадров отрисовки (FPS).

3. **Сетка и координаты**:
   - Поле разделено на сетку размером `gridWidth` x `gridHeight` ячеек (размер ячейки `gridSize = 20` пикселей).
   - Змейка и еда оперируют дискретными координатами структуры `Point{X, Y}`.

4. **Интерфейс пользователя (UI)**:
   - Шрифт загружается динамически из встроенных ресурсов Ebitengine (`github.com/hajimehoshi/ebiten/v2/examples/resources/fonts`).
   - Используется библиотека `github.com/hajimehoshi/ebiten/v2/text/v2` для вывода текста.

5. **Правила сборки**:
   - Сборка под Windows из операционной системы Linux выполняется с отключенным CGO и флагами для скрытия консольного окна:
     `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags=ebitengine_gofmt -ldflags="-H windowsgui" -o snake.exe main.go`
   - Прямая сборка на Windows:
     `go build -ldflags="-H windowsgui" -o snake.exe main.go`
