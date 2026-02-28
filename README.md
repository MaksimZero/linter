Запуск тестов
Перейдите в директорию проекта и выполните:

go test -v ./...

Установка
Установите линтер через go install:

go install github.com/MaksimZero/linter/cmd/myloggerlint@latest

Или соберите из исходников:

git clone https://github.com/MaksimZero/linter
cd linter
go build -o myloggerlint ./cmd/myloggerlint

Использование
Запустите линтер на нужном пакете или файле:
myloggerlint ./...

Интеграция с golangci-lint
Соберите плагин:
cd linter
CGO_ENABLED=1 go build -buildmode=plugin -o myloggerlint.so plugin/myloggerlint.go

Добавьте в .golangci.yml вашего проекта:
linters:
  settings:
    custom:
      myloggerlint:
        path: /полный/путь/к/myloggerlint.so
  enable:
    - myloggerlint

Запустите golangci-lint: golangci-lint run
