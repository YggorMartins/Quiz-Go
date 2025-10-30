
Quiz-Go

Um jogo de quiz interativo desenvolvido em Go, onde os usuários respondem perguntas de múltipla escolha em temas específicos, com limite de tempo e sistema de pontuação.

## Descrição

Este projeto é um quiz simples que permite aos usuários escolher entre três temas: História, Inglês e Conhecimentos Gerais. As perguntas são carregadas de arquivos CSV, com opções embaralhadas aleatoriamente para maior desafio. O jogo inclui um timer de 10 segundos por pergunta e calcula a pontuação final.

## Funcionalidades

- **Seleção de Tema**: Escolha entre História, Inglês ou Conhecimentos Gerais.
- **Perguntas Aleatórias**: As opções de resposta são embaralhadas a cada execução para evitar padrões.
- **Timer**: Cada pergunta tem um limite de 10 segundos. Se o tempo acabar, o jogo é encerrado.
- **Pontuação**: 10 pontos por resposta correta. No final, exibe a pontuação total.
- **Interface Simples**: Interação via terminal com mensagens em português.

## Como Executar

### Pré-requisitos
- Go instalado (versão 1.16 ou superior).
- Arquivos CSV no mesmo diretório do executável (veja "Estrutura dos Arquivos").

### Passos
1. Clone ou baixe o código-fonte.
2. Certifique-se de que os arquivos CSV estejam presentes (veja abaixo).
3. Execute o comando:
   ```
   go run main.go
   ```
4. Siga as instruções no terminal: digite seu nome, escolha o tema e responda as perguntas.

## Estrutura dos Arquivos

- **main.go**: Código principal do jogo.
- **historia.csv**: Perguntas sobre História (formato CSV).
- **ingles.csv**: Perguntas sobre Inglês (formato CSV).
- **gerais.csv**: Perguntas sobre Conhecimentos Gerais (formato CSV).

### Formato dos CSVs
Cada arquivo CSV deve ter o seguinte formato (sem cabeçalho no arquivo, mas incluído aqui para clareza):
```
Pergunta,Opção 1,Opção 2,Opção 3,Opção 4,Resposta Correta
Qual foi o ano da Independência do Brasil?,1822,1808,1500,1922,1
```

- A "Resposta Correta" indica o índice da opção correta (1 a 4, baseado na ordem original).
- O código embaralha as opções automaticamente, ajustando a resposta.

## Dependências

- `bufio`: Para leitura de entrada do usuário.
- `encoding/csv`: Para processar arquivos CSV.
- `fmt`: Para saída formatada.
- `math/rand`: Para embaralhamento aleatório.
- `os`: Para abertura de arquivos.
- `strconv`: Para conversão de strings.
- `strings`: Para manipulação de strings.
- `time`: Para timer e seed aleatório.

## Como Contribuir

1. Faça um fork do repositório.
2. Adicione novas perguntas aos CSVs ou melhore o código.
3. Teste as mudanças.
4. Envie um pull request.

## Licença

Este projeto é de código aberto e pode ser usado livremente. Não há licença específica aplicada.

---

Para dúvidas ou sugestões, sinta-se à vontade para abrir uma issue!
