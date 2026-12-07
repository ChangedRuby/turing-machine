# Máquina de Turing: multiplicação em unário

Máquina de Turing de fita única que valida contas no formato `1ᵃX1ᵇ=1ᶜ`.
Ela aceita a palavra se, e somente se, a × b = c.

Exemplo: `111X11=111111` representa 3 × 2 = 6.

## Autômato

![Diagrama de estados da máquina](automato.png)

`1/A,D` quer dizer: leu `1`, escreve `A`, anda para a direita (`E` é esquerda e `_` é o branco).
Se não há seta para o símbolo lido, a máquina rejeita.

## Como executar

É preciso ter o [Go](https://go.dev/dl/) instalado (1.21 ou mais novo). Na pasta do projeto:

```
go run main.go "111X11=111111"
```

Saída:

```
ACEITA: 132 passos
```

Sem a palavra, o programa pede uma pelo teclado:

```
go run main.go
```

## Opções

As opções vêm antes da palavra e podem ser combinadas.

| Opção | O que faz |
|---|---|
| `-passos` | mostra o estado, a fita e a cabeça a cada passo |
| `-nocolor` | tira as cores |

```
go run main.go -passos "111X11=111111"
go run main.go -nocolor -passos "111X11=111111"
```

No `-passos`, a cabeça fica entre colchetes:

```
passo     28  q4         [1] 1  1  X  1  1  =  1  1  1  1  1  1
passo     29  q5          A [1] 1  X  1  1  =  1  1  1  1  1  1
```

| Marca | Significado |
|---|---|
| `A` | 1 de a já usado |
| `Y` | 1 de b usado na rodada |
| `Z` | 1 de c já riscado |

Se aparecerem códigos como `[32m` na saída, o terminal não suporta cores: use `-nocolor`.

## Entrada

- Use aspas em volta da palavra.
- O `X` é maiúsculo.
- Espaços são descartados: `"111 X 11 = 111111"` também funciona.

## Casos de teste

| Entrada | Resultado | Passos |
|---|---|---|
| `111X11=111111` | aceita | 132 |
| `111X11=11111` | rejeita | 106 |
| `111X11=1111111` | rejeita | 133 |
| `X111=` | aceita | 18 |
| `111X=` | aceita | 36 |
| `11X11X11=1111` | rejeita | 5 |

Com `main_test.go` e `go.mod` na pasta, os testes rodam com:

```
go test .
```
