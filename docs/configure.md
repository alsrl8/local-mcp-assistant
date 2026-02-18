# Configure

## 환경 변수

| 변수 | 설명 |
|------|------|
| `MCP_ASSISTANT_CONFIG` | config.yaml 파일 경로 (필수) |

Claude Desktop 설정에서 환경변수를 지정합니다:

```json
{
  "mcpServers": {
    "assistant": {
      "command": "wsl.exe",
      "args": [
        "bash", "-c",
        "MCP_ASSISTANT_CONFIG=/home/user/.config/mcp-assistant/config.yaml /home/user/.local/bin/mcp-assistant"
      ]
    }
  }
}
```

## config.yaml

### 전체 구조

```yaml
databases:
  - name: "mydb"
    host: "localhost"
    port: 5432
    user: "myuser"
    password: "mypassword"
    dbname: "mydb"

editable_yaml:
  - /home/user/project/settings.yaml
  - /home/user/project/deploy.yaml
```

---

### 데이터베이스 설정

PostgreSQL 데이터베이스 연결 정보를 등록합니다. 여러 개의 데이터베이스를 등록할 수 있습니다.

```yaml
databases:
  - name: "mydb"
    host: "localhost"
    port: 5432
    user: "myuser"
    password: "mypassword"
    dbname: "mydb"
  - name: "analytics"
    host: "db.example.com"
    port: 5432
    user: "reader"
    password: "readerpass"
    dbname: "analytics"
```

| 필드 | 타입 | 설명 |
|------|------|------|
| `name` | string | 도구에서 참조할 이름 (고유해야 함) |
| `host` | string | PostgreSQL 서버 호스트 |
| `port` | int | PostgreSQL 서버 포트 |
| `user` | string | 접속 사용자 |
| `password` | string | 접속 비밀번호 |
| `dbname` | string | 데이터베이스 이름 |

### 수정 가능한 YAML 파일 설정

`edit_yaml` 도구로 수정을 허용할 YAML 파일 경로를 등록합니다. 여기에 등록되지 않은 파일은 수정할 수 없습니다.

```yaml
editable_yaml:
  - /home/user/project/settings.yaml
  - /home/user/project/deploy.yaml
```

> **주의**: 절대 경로로 지정해야 합니다.

---

## 도구 사용 예제

### 데이터베이스

#### 등록된 데이터베이스 목록 확인

```
사용자: 등록된 DB 목록 보여줘
```

`list_databases` 도구가 호출되어 config.yaml에 등록된 데이터베이스 이름 목록을 반환합니다.

```json
{ "databases": ["mydb", "analytics"] }
```

#### 테이블 스키마 조회

```
사용자: mydb 데이터베이스의 users 테이블 구조 알려줘
```

`describe_schema` 도구가 호출됩니다:
- `database`: `"mydb"`
- `table`: `"users"` (생략 시 전체 테이블 반환)

```json
{
  "tables": [
    {
      "name": "users",
      "columns": [
        { "name": "id", "type": "integer", "nullable": false },
        { "name": "email", "type": "character varying", "nullable": false },
        { "name": "created_at", "type": "timestamp without time zone", "nullable": true }
      ]
    }
  ]
}
```

#### SELECT 쿼리 실행

```
사용자: mydb에서 최근 가입한 사용자 5명 조회해줘
```

`query_db` 도구가 호출됩니다:
- `database`: `"mydb"`
- `query`: `"SELECT id, email, created_at FROM users ORDER BY created_at DESC LIMIT 5"`

```json
{
  "result": [
    { "id": 42, "email": "user42@example.com", "created_at": "2025-01-15T10:30:00Z" },
    { "id": 41, "email": "user41@example.com", "created_at": "2025-01-14T08:20:00Z" }
  ]
}
```

> **주의**: `query_db`는 SELECT 쿼리만 허용됩니다. 데이터 변경은 `execute_db`를 사용하세요.

#### INSERT 실행

```
사용자: mydb의 users 테이블에 새 사용자를 추가해줘
```

`execute_db` 도구가 호출됩니다:
- `database`: `"mydb"`
- `query`: `"INSERT INTO users (email) VALUES ('newuser@example.com')"`

```json
{ "rows_affected": 1, "message": "1 row(s) affected" }
```

#### UPDATE 실행

```
사용자: id가 42인 사용자의 이메일을 변경해줘
```

`execute_db` 도구가 호출됩니다:
- `database`: `"mydb"`
- `query`: `"UPDATE users SET email = 'updated@example.com' WHERE id = 42"`

```json
{ "rows_affected": 1, "message": "1 row(s) affected" }
```

#### DELETE 실행

```
사용자: id가 1인 사용자를 삭제해줘
```

`execute_db` 도구가 호출됩니다:
- `database`: `"mydb"`
- `query`: `"DELETE FROM users WHERE id = 1"`

```json
{ "rows_affected": 1, "message": "1 row(s) affected" }
```

> **주의**: `execute_db`는 INSERT, UPDATE, DELETE만 허용됩니다. DROP, TRUNCATE, ALTER 등 DDL은 실행할 수 없습니다.

### YAML 파일 수정 (edit_yaml)

`edit_yaml` 도구는 config.yaml의 `editable_yaml`에 등록된 파일만 수정할 수 있습니다.

#### 설정 예시

config.yaml:
```yaml
editable_yaml:
  - /home/user/project/settings.yaml
```

대상 파일 (`/home/user/project/settings.yaml`):
```yaml
server:
  host: "0.0.0.0"
  port: 8080
logging:
  level: "info"
  output: "stdout"
```

#### 값 변경

```
사용자: settings.yaml의 서버 포트를 9090으로 변경해줘
```

`edit_yaml` 도구가 호출됩니다:
- `path`: `"/home/user/project/settings.yaml"`
- `key`: `"server.port"`
- `value`: `"9090"`

결과:
```json
{ "message": "updated server.port in /home/user/project/settings.yaml" }
```

#### 등록되지 않은 파일 수정 시도

```
사용자: /etc/nginx/nginx.yaml 수정해줘
```

```
error: path not allowed: /etc/nginx/nginx.yaml (must be registered in editable_yaml)
```

#### dot notation 규칙

| 키 예시 | 대상 |
|---------|------|
| `server.port` | server 하위의 port |
| `server.host` | server 하위의 host |
| `logging.level` | logging 하위의 level |
| `items.0.name` | items 배열의 첫 번째 요소의 name |
