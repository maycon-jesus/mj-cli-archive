# 📄 Padrões de Documentação de Código (Go)

Este documento define os padrões obrigatórios para documentação de código via comentários no projeto Go.

---

## ✅ Regras Gerais

- Utilize **comentários no padrão GoDoc**:
  - O comentário deve iniciar com o **nome do elemento** (constante, struct, função, etc.).
- A documentação deve ser em **inglês**, clara e objetiva.
- Utilize **presente simples** para descrever o comportamento (ex.: `Returns the current status`).
- Documente todos os **elementos exportados e não exportados** (públicos e privados):
  - Constantes
  - Variáveis globais
  - Structs e seus campos
  - Interfaces
  - Funções e métodos

---

## ✅ Padrões Obrigatórios

| Elemento       | Formato do Comentário |
|---------------|------------------------|
| **Constante** | `// NAME describes what the constant represents` |
| **Variável**  | `// VariableName explains its purpose` |
| **Struct**    | `// StructName short description of its purpose` |
| **Campo**     | `// FieldName explains its meaning or role` |
| **Função**    | `// FunctionName describes what the function does` |

---

## ✅ Exemplos

### **Constantes**
```go
// STATUS_PENDING indicates the operation is waiting to start
STATUS_PENDING = "pending"
```

### **Struct com Campos**

```go
// ExecutableBase provides the foundation for executable operations with status tracking.
// It manages execution state, timestamps, error handling, and logging capabilities.
type ExecutableBase struct {
    // Status represents the current state of the operation (pending, running, success, failed)
    Status string `json:"status,omitempty"`

    // StartTimestamp records when the operation began (Unix timestamp)
    StartTimestamp int64 `json:"startTimestamp,omitempty"`

    // EndTimestamp records when the operation completed (Unix timestamp)
    EndTimestamp int64 `json:"endTimestamp,omitempty"`

    // Error contains the error message if the operation failed
    Error string `json:"error,omitempty"`

    // Logger provides logging capabilities for the operation
    Logger Logger `json:"logger,omitempty"`
}
```

### **Funções e Métodos**

```go
// GetStatus returns the current status of the executable operation
func (e *ExecutableBase) GetStatus() string {
    return e.Status
}

// SetStatusFailed marks the operation as failed, records the error and end time
func (e *ExecutableBase) SetStatusFailed(err error) {
    e.setStatus(STATUS_FAILED)
    e.Error = err.Error()
    e.EndTimestamp = time.Now().Unix()
}
```

---

## ✅ Boas Práticas

✔ Seja objetivo e direto
✔ Use terminologia consistente com a linguagem Go
✔ Mantenha comentários sincronizados com o código
✔ Documente comportamentos e efeitos colaterais importantes
✔ Para métodos privados, use comentários mais curtos, mas claros

---

## ✅ Exemplo Completo

```go
// Executable extends ExecutableBase with retry and timeout capabilities.
// It provides configurable execution limits and automatic retry functionality.
type Executable struct {
    ExecutableBase

    // MaxDuration defines the maximum execution time in seconds (0 = no timeout)
    MaxDuration int `json:"maxDuration"`

    // MaxRetries defines the maximum number of retry attempts
    MaxRetries int `json:"maxRetries"`

    // RetryInterval defines the wait time between retries in seconds
    RetryInterval int `json:"retryInterval"`

    // RetryCount tracks the current number of retry attempts
    RetryCount int `json:"retryCount,omitempty"`
}

// Timeout returns a channel that will receive a signal after the maximum duration expires.
// Returns nil if no timeout is configured (MaxDuration <= 0).
func (e *Executable) Timeout() <-chan time.Time {
    if e.MaxDuration <= 0 {
        return nil
    }
    return time.After(time.Duration(e.MaxDuration) * time.Second)
}
```

---

### ✅ Observação

Estes padrões são obrigatórios para todas as contribuições no repositório. Pull Requests que não seguirem essas diretrizes poderão ser rejeitados.