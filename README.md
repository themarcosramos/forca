# Jogo da Forca - API REST em Go

Um jogo da forca interativo implementado como API REST usando Go e o framework Echo.

##  Descrição

Este projeto é um servidor HTTP que implementa o jogo da forca clássico. O servidor escolhe uma palavra aleatória de uma lista e você tenta adivinhar a palavra, letra por letra ou tentando a palavra completa.

##  Como Executar

### Pré-requisitos
- Go 1.16+ instalado
- Dependência: `github.com/labstack/echo/v4`

### Instalação das dependências
```bash
go mod download
```

### Iniciar o servidor
```bash
go run main.go
```

O servidor iniciará em `http://localhost:1323`

## Endpoints da API

### 1. GET `/word/new`
Inicia um novo jogo e retorna a palavra com underscores.

**Exemplo:**
```bash
curl http://localhost:1323/word/new
```

**Resposta:**
```
word: ______
```

### 2. GET `/word`
Retorna o estado atual da palavra sendo descoberta.

**Exemplo:**
```bash
curl http://localhost:1323/word
```

**Resposta:**
```
word: pe____a
```

### 3. POST `/word`
Envia uma letra ou tenta adivinhar a palavra completa.

**Headers:**
```
Content-Type: application/json
```

**Body JSON:**
```json
{
  "letter": "e"
}
```

**Exemplo com letra:**
```bash
curl -X POST http://localhost:1323/word \
  -H "Content-Type: application/json" \
  -d '{"letter":"e"}'
```

**Exemplo com palavra completa:**
```bash
curl -X POST http://localhost:1323/word \
  -H "Content-Type: application/json" \
  -d '{"letter":"peteca"}'
```

**Resposta (vitória):**
```
word: Parabéns! Você ganhou!
```

##  Palavras Disponíveis

O jogo escolhe aleatoriamente entre as seguintes palavras:
- peteca
- luz
- janela
- abacaxi
- suquinho

## Tecnologias Utilizadas

- **Linguagem:** Go
- **Framework Web:** Echo v4
- **Porta:** 1323

##  Como Jogar

1. Execute `go run main.go` para iniciar o servidor
2. Acesse `/word/new` para começar um novo jogo
3. Use `/word` para ver o estado atual
4. Envie requisições POST para `/word` com letras para tentar adivinhar
5. Ou envie a palavra completa para tentar ganhar de uma vez
6. Quando descobrir todas as letras, você ganha!

## Estrutura do Código

- **GameState:** Estrutura que armazena o estado atual do jogo (palavras, palavra escolhida, palavra visível)
- **initGame():** Inicializa um novo jogo escolhendo uma palavra aleatória
- **processLetter():** Processa a tentativa do jogador (letra ou palavra completa)
- **Endpoints:** GET e POST para gerenciar o jogo via HTTP

##  Recursos

✅ Escolhe palavra aleatória  
✅ Reconhece letras corretamente  
✅ Permite tentar a palavra completa  
✅ Mostra progresso da descoberta  
✅ Valida entrada do usuário  
✅ Declara vitória quando apropriado  
