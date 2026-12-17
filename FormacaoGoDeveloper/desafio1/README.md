# Desafio: Conversão de Kelvin para Celsius

Este projeto foi desenvolvido como parte da formação **Go Developer** da [DIO](https://www.dio.me/).

O desafio consiste em exibir a temperatura de ebulição da água em **Kelvin** e converter esse valor para **Celsius**.

## Arquivos do projeto

- [`desafio.go`](desafio.go): implementação da conversão.
- [`desafio-1.png`](desafio-1.png): imagem de referência do desafio.

## Objetivo

Praticar os fundamentos da linguagem Go, incluindo:

- declaração de constantes;
- criação e uso de variáveis;
- conversão de unidades;
- interpolação e formatação de valores com `fmt.Printf`.

## Regra de conversão

A conversão de Kelvin para Celsius é feita pela fórmula:

```text
°C = K - 273,15
```

Neste desafio, a temperatura utilizada é:

```text
K = 373,15
```

Portanto:

```text
°C = 373,15 - 273,15 = 100,00
```

## Pré-requisitos

- [Go](https://go.dev/dl/) instalado;
- terminal ou prompt de comando.

Para verificar a instalação do Go:

```bash
go version
```

## Como executar

Na pasta do projeto, execute:

```bash
go run desafio.go
```

Também é possível gerar um executável:

```bash
go build -o desafio desafio.go
```

No Windows, execute o arquivo gerado com:

```powershell
.\desafio.exe
```

## Compilação

Para compilar o programa sem executar:

```bash
go build desafio.go
```

## Saída esperada

```text
A temperatura de ebulição da água em Kelvin é: 373.15
 que corresponde a: 100.00°C
```

## Estrutura do projeto

```text
desafio1/
├── desafio.go
├── desafio-1.png
└── README.md
```

## Código principal

O valor da temperatura de ebulição é armazenado na constante `ebulicaoK`. Em seguida, o programa aplica a fórmula de conversão e imprime os resultados com duas casas decimais.

