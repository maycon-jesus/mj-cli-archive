## Documentação: arquivo de workflow do Automator

Este documento descreve o formato do arquivo de workflow usado pelo automator (`steps.json`), os campos principais, exemplos e boas práticas.

### Objetivo

Explicar a estrutura do arquivo de workflow para que seja possível criar e entender automações usando o automator do projeto.

### Checklist (requisitos cobertos)
- Descrever chaves top-level: `variables`, `steps`, `blocks`. — Done
- Documentar campos de cada step: `name`, `type`, `data`, `saveData`, `maxDuration`, `maxRetries`, `retryInterval`, `softFail`. — Done
- Exemplos de tipos comuns: `print`, `request`, `wait`, `condition`. — Done
- Mostrar uso de templates (`{{var}}`) e como salvar dados de resposta. — Done

## Estrutura geral

O arquivo é um JSON com a estrutura básica:

- `variables` (opcional): mapa de variáveis globais que podem ser usadas nos templates.
- `steps`: array de passos sequenciais do workflow.
- `blocks` (opcional): objeto com blocos nomeados que podem ser referenciados por passos de condição.

Exemplo mínimo:

```json
{
  "variables": { "name": "world" },
  "steps": [ /* lista de steps */ ],
  "blocks": { /* blocos opcionais */ }
}
```

## Variáveis e templates

Variáveis definidas em `variables` podem ser referenciadas usando a sintaxe de template `{{varName}}` em qualquer campo de `data` (por exemplo: mensagens, URLs, bodies). As variáveis também podem conter templates que referenciam outras variáveis.

Exemplo:

```json
"variables": { "greeting": "Hello, {{name}}", "name": "Alice" }
```

No momento da execução, `{{greeting}}` será expandido para `Hello, Alice`.

## Steps

Cada item em `steps` representa um passo sequencial do workflow. Campos usuais:

- `name` (string, opcional): nome descritivo do passo.
- `type` (string, obrigatório): tipo do step — por exemplo `print`, `request`, `wait`, `condition`.
- `data` (objeto, opcional): informações específicas ao tipo do step (ex.: `message` para `print`, `url`/`method` para `request`).
- `saveData` (objeto, opcional): mapeamento para salvar partes da resposta em variáveis utilizáveis depois; o valor à direita é uma expressão/path no resultado (ex.: `response_data.status`).
- `maxDuration` (int, opcional): tempo máximo em segundos permitido para o step antes de timeout.
- `maxRetries` (int, opcional): número máximo de tentativas em caso de falha.
- `retryInterval` (int, opcional): intervalo em segundos entre tentativas.
- `softFail` (bool, opcional): quando `true`, falha do step não cancela obrigatoriamente todo o workflow (depende da implementação do runner).

Obs.: alguns campos são específicos do tipo de step e descritos abaixo.

### Tipo: print

Usado para imprimir logs / mensagens.

Campos em `data`:
- `message` (string): mensagem a ser exibida (suporta templates).

Exemplo:

```json
{
  "name": "Say hello",
  "type": "print",
  "data": { "message": "Hello, {{name}}" }
}
```

### Tipo: request

Faz uma chamada HTTP.

Campos em `data` (comuns):
- `method` (string): GET, POST, PUT, DELETE, etc.
- `url` (string): endpoint (suporta templates).
- `headers` (objeto, opcional): cabeçalhos HTTP.
- `body` (string|object, opcional): payload (suporta templates).

Exemplo e `saveData`:

```json
{
  "name": "Fetch data",
  "type": "request",
  "data": {
    "method": "GET",
    "url": "https://api.example.com/data"
  },
  "saveData": {
    "statusCode": "response_data.status",
    "body": "response_data.body"
  }
}
```

Nesse exemplo, `statusCode` e `body` serão salvos como variáveis de execução (dependendo do runner) para uso posterior como `{{statusCode}}` ou via caminhos compostos como `response_data`.

### Tipo: wait

Faz uma pausa/sleep.

Campos em `data`:
- `duration` (string|int): tempo em segundos para aguardar.

Exemplo:

```json
{ "type": "wait", "name": "Wait 1", "data": { "duration": "10" } }
```

### Tipo: condition

Avalia uma condição e redireciona para um bloco (`blocks`) dependendo do resultado.

Campos em `data`:
- `condition` (string): expressão que pode usar templates/variáveis; o executor avalia como expressão booleana.
- `then` (string): id do bloco para executar se `true`.
- `else` (string, opcional): id do bloco para executar se `false`.

Exemplo:

```json
{
  "name": "Check status",
  "type": "condition",
  "data": {
    "condition": "{{teste}} == {{response_data.status}}",
    "then": "block-1",
    "else": "block-2"
  }
}
```

## Blocks

`blocks` é um objeto onde cada chave é um id de bloco (por exemplo `block-1`) e o valor é um array de steps que serão executados quando o bloco for invocado.

Exemplo:

```json
"blocks": {
  "block-1": [ { "type": "print", "message": "Executing block 1" } ],
  "block-2": [ { "type": "print", "message": "Executing block 2" } ]
}
```

Note que steps dentro de `blocks` frequentemente usam um formato ligeiramente reduzido (ex.: `type` e `message` diretamente); o executor normaliza esses objetos internamente.

## Execução e resultado (runs / result.json)

Durante/apos execução o integrador escreve um `result.json` com informações de execução: status do workflow, timestamp, erros, variáveis finais, `steps` com meta (retryCount, runs, logger) e `runs` internas. Isso é útil para debugging e observabilidade.

Exemplo (trecho do `result.json` gerado):

```json
{
  "status": "failed",
  "error": "retries limit reached for workflow",
  "variables": { "teste": "Hello, {{name}}" },
  "steps": [ /* passos com meta de execução */ ],
  "runs": [ /* histórico de tentativas */ ]
}
```

## Boas práticas e recomendações

- Dê `name` descritivos a cada step para facilitar o debug.
- Use `maxDuration` e `maxRetries` para passos potencialmente lentos (requests). Teste valores seguros.
- Use `saveData` para extrair apenas os campos necessários das respostas HTTP — evite salvar objetos grandes quando não preciso.
- Prefira blocos pequenos e reutilizáveis para manter o fluxo legível.
- Valide JSON com `schema.json` (quando disponível) antes de rodar.

## Exemplo completo (combinado)

Abaixo está um exemplo inspirado em `steps.json` do repositório:

```json
{
  "variables": { "teste": "400" },
  "steps": [
    { "name": "Step 1", "type": "print", "data": { "message": "Hello, World!" } },
    { "name": "HTTP Get", "type": "request", "data": { "method": "GET", "url": "https://api.example.com/data" }, "saveData": { "statusCode": "response_data.status" } },
    { "name": "Check status", "type": "condition", "data": { "condition": "{{teste}} == {{response_data.status}}", "then": "block-1", "else": "block-2" } }
  ],
  "blocks": {
    "block-1": [ { "type": "print", "message": "Executing block 1" } ],
    "block-2": [ { "type": "print", "message": "Executing block 2" } ]
  }
}
```

## Perguntas frequentes rápidas

- Como usar variáveis dinâmicas? — Use `{{var}}`. Variáveis podem ser definidas em `variables` ou salvas via `saveData` em `request`.
- Posso chamar blocos aninhados? — Sim, um bloco pode conter pasos que por sua vez direcionam para outros blocos via `condition`.
- O que acontece em timeout? — O executor marca o step como falhado e aplica retry logic conforme `maxRetries` e `retryInterval`.

## Próximos passos sugeridos

- Implementar exemplos adicionais para `request` com `headers` e `body`.
- Adicionar um comando de validação que use `schema.json` para validar o workflow antes de executar.

---

Arquivo fonte de exemplo: `steps.json` no repositório. Para dúvidas sobre campos específicos, consulte o código do executor em `pkg/automator`.
