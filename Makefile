.PHONY: run test test-coverage coverage-html coverage-clean

run:
	go run cmd/main.go

test:
	go test -v ./...

test-coverage:
	@echo "Executando testes com coverage..."
	@mkdir -p coverage
	@go test -coverprofile=coverage/coverage.out ./...
	@go tool cover -func=coverage/coverage.out
	@echo "Coverage profile salvo em: coverage/coverage.out"

coverage-html:
	@echo "Gerando relatório HTML de coverage..."
	@mkdir -p coverage
	@go test -coverprofile=coverage/coverage.out ./...
	@$(shell go env GOPATH)/bin/gocov convert coverage/coverage.out | $(shell go env GOPATH)/bin/gocov-html > coverage/coverage.html
	@echo "Relatório HTML gerado em: coverage/coverage.html"
	@echo "Abra o arquivo coverage/coverage.html no seu navegador para visualizar"

coverage-clean:
	@echo "Limpando arquivos de coverage..."
	@rm -rf coverage/
	@echo "Arquivos de coverage removidos"
