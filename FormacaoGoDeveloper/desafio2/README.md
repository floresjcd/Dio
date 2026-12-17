# Desafio 2: Resolvendo Problemas Númericos com Go

Este projeto foi desenvolvido como parte da formação **Go Developer** da [DIO](https://www.dio.me/).

Os exercícios desta pasta praticam o uso de loops e estruturas condicionais em Go.

## Parte 1 - Números divisíveis por 3 entre 1 e 100

### Objetivo

Exibir todos os números divisíveis por 3 no intervalo de 1 a 100.

### Arquivo

- [`parte1.go`](parte1.go)

### Funcionamento

O programa percorre os números de 1 a 100 com `for`. Para verificar a divisibilidade, utiliza o operador de resto `%`:

```go
if i%3 == 0 {
    fmt.Println(i)
}
```

Quando o resto da divisão por 3 é zero, o número é impresso.

### Como executar

Na pasta `desafio2`, execute:

```bash
go run parte1.go
```

### Saída esperada

```text
Números divisíveis por 3 de 1 a 100:
3
6
9
12
...
99
```

## Parte 2 - PIN e PAN

### Objetivo

Percorrer os números de 1 a 100 e substituí-los por palavras conforme as regras:

- múltiplos de 3: imprimir `PIN`;
- múltiplos de 5: imprimir `PAN`;
- números que não são múltiplos de 3 ou 5: não imprimir.

### Arquivo

- [`parte2.go`](parte2.go)

### Funcionamento

O programa percorre os números de 1 a 100 e verifica primeiro os múltiplos de 3:

```go
if i%3 == 0 {
    fmt.Println("PIN")
} else if i%5 == 0 {
    fmt.Println("PAN")
}
```

O uso de `else if` faz com que os múltiplos de 15 não sejam processados mais de uma vez pela condição de 3.

### Como executar

Na pasta `desafio2`, execute:

```bash
go run parte2.go
```

## Pré-requisitos

- [Go](https://go.dev/dl/) instalado.
- Terminal ou prompt de comando.

Para verificar a instalação:

```bash
go version
```

## Estrutura do projeto

```text
desafio2/
├── parte1.go
├── parte2.go
└── README.md
```
