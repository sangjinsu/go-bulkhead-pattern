# Bulkhead Pattern 구현

<div align="center">

![Go](https://img.shields.io/badge/Go-1.25.1-00ADD8?style=flat&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2.52.9-00ADD8?style=flat&logo=fiber&logoColor=white)

![License](https://img.shields.io/badge/license-MIT-97CA00?style=flat)
![Pattern](https://img.shields.io/badge/pattern-Bulkhead-FF6B6B?style=flat&logo=amazonapigateway&logoColor=white)
![Docs](https://img.shields.io/badge/docs-한국어-007EC6?style=flat&logo=googledocs&logoColor=white)

</div>

Go Fiber 웹 애플리케이션으로 시스템 탄력성과 장애 격리를 위한 **Bulkhead Pattern(격벽 패턴)** 을 시연합니다. 이 패턴은 시스템의 한 부분에서 발생한 장애가 다른 부분으로 전파되는 것을 리소스 격리를 통해 방지합니다.

## 🎯 Bulkhead Pattern이란?

Bulkhead 패턴은 선박의 격벽에서 영감을 받았습니다. 선박의 한 구획이 파손되면 그 구획만 침수되고 전체 선박은 침몰하지 않습니다. 마찬가지로 이 패턴은

- **리소스 격리**: 각 API 엔드포인트가 독립적인 리소스 풀을 가짐
- **동시성 제한**: 세마포어를 사용하여 동시 요청 수 제한
- **연쇄 장애 방지**: 한 API의 과부하가 다른 API에 영향을 주지 않음
- **시스템 안정성 보호**: 초과 요청을 빠르게 거부 (HTTP 429)

## 🏗️ 아키텍처

```plaintext
bulkhead-pattern/
├── cmd/
│   └── main.go                 # 애플리케이션 진입점
├── config/
│   └── app.go                  # Fiber 앱 설정
├── middleware/
│   └── bulkhead/
│       └── bulkhead.go         # 세마포어 기반 bulkhead 구현
├── handlers/
│   ├── fast.go                 # Fast API 핸들러 (100ms 지연)
│   ├── slow.go                 # Slow API 핸들러 (5초 지연)
│   ├── health.go               # 헬스체크 핸들러
│   └── hello.go                # 기본 API 핸들러
├── routes/
│   └── routes.go               # Bulkhead 설정이 적용된 라우트 정의
├── test/
│   ├── helpers_test.go         # 테스트 유틸리티
│   ├── integration_test.go     # 통합 테스트 시나리오
│   ├── load_test.go            # 부하 및 벤치마크 테스트
│   └── simple_test.go          # 기본 bulkhead 테스트
├── test.md                     # 포괄적인 테스트 가이드 (한국어)
├── go.mod
└── README.md
```

## 🚀 API 엔드포인트

| 엔드포인트       | 동시성 제한 | 처리 시간 | 목적                 |
| ---------------- | ----------- | --------- | -------------------- |
| `GET /health`    | 제한 없음   | 즉시      | 헬스체크             |
| `GET /api/hello` | 제한 없음   | 즉시      | 기본 API             |
| `GET /api/fast`  | **10개**    | 100ms     | 빠른 작업 시뮬레이션 |
| `GET /api/slow`  | **3개**     | 5초       | 느린 작업 시뮬레이션 |

### 주요 특징

- **Fast API**: 최대 10개의 동시 요청 처리, 초과 요청은 429로 거부
- **Slow API**: 최대 3개의 동시 요청 처리, 시스템 과부하 방지
- **독립적인 풀**: 각 API의 제한은 서로 격리되어 있음

## 🔧 설치 및 설정

### 사전 요구사항

- Go 1.25.1 이상
- Fiber 외 추가 외부 의존성 없음

### 의존성 설치

```bash
go mod download
```

### 서버 실행

```bash
go run cmd/main.go
```

서버는 `http://localhost:3000`에서 시작됩니다.

## 🧪 테스트

### 모든 테스트 실행

```bash
cd test
go test -v
```

### 특정 테스트 스위트 실행

```bash
# 기본 bulkhead 동작 테스트
go test -v -run TestSimpleBulkhead

# API 격리 테스트
go test -v -run TestIsolationBetweenAPIs

# 부하 테스트
go test -v -run TestConcurrentLoad

# 벤치마크
go test -bench=. -benchtime=10s
```

상세한 테스트 가이드는 [test.md](test.md)를 참조하세요.

## 💡 Bulkhead 동작 방식

### 예시: 동시성 제한 테스트

**Fast API (10개 동시 제한):**

```bash
# 15개 동시 요청 전송
for i in {1..15}; do
  curl http://localhost:3000/api/fast &
done
wait

# 결과: 10개 성공 (200), 5개 거부 (429)
```

**Slow API (3개 동시 제한):**

```bash
# 5개 동시 요청 전송
for i in {1..5}; do
  curl http://localhost:3000/api/slow &
done
wait

# 결과: 3개 성공 (200), 2개 거부 (429)
```

### 격리 테스트

```bash
# Slow API를 포화시킴 (백그라운드)
for i in {1..5}; do
  curl http://localhost:3000/api/slow &
done

# Fast API는 여전히 정상 작동
curl http://localhost:3000/api/fast
# 200 OK 반환 - Slow API 과부하에 영향받지 않음
```

## 🛡️ 구현 상세

### Bulkhead 미들웨어

Bulkhead는 Go 채널을 세마포어로 사용하여 구현됩니다:

```go
type Bulkhead struct {
    semaphore chan struct{}
}

func (b *Bulkhead) Middleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        select {
        case b.semaphore <- struct{}{}:
            defer func() { <-b.semaphore }()
            return c.Next()
        default:
            return c.Status(429).JSON(fiber.Map{
                "error": "Too many requests",
            })
        }
    }
}
```

### 라우트 설정

각 엔드포인트는 독립적인 bulkhead 인스턴스를 가집니다:

```go
slowBulkhead := bulkhead.New(3)   // 최대 3개 동시
fastBulkhead := bulkhead.New(10)  // 최대 10개 동시

app.Get("/api/slow", slowBulkhead.Middleware(), handlers.SlowHandler)
app.Get("/api/fast", fastBulkhead.Middleware(), handlers.FastHandler)
```

## 📊 예상 테스트 결과

```text
=== RUN   TestSimpleBulkhead/FastAPI_Bulkhead
Fast API Test (max 10 concurrent):
  Success: 10
  Rejected: 5
  Errors: 0

=== RUN   TestSimpleBulkhead/SlowAPI_Bulkhead
Slow API Test (max 3 concurrent):
  Success: 3
  Rejected: 2
  Errors: 0
  Max Duration: ~5s

=== RUN   TestSimpleBulkhead/Isolation_Test
Fast API while Slow API is saturated:
  Success: 5
  Rejected: 0
✅ Isolation verified
```

## 🔍 검증 체크리스트

- [x] **동시성 제어**: 성공 요청 수 ≤ 설정된 제한값
- [x] **거부 처리**: 초과 요청은 HTTP 429 반환
- [x] **격리**: 한 API의 부하가 다른 API에 영향 없음
- [x] **복구**: 부하 제거 후 시스템이 정상 상태로 복구
- [x] **성능**: Fast API < 1초, Slow API ≈ 5초

## 🛠️ 기술 스택

- **언어**: Go 1.25.1
- **프레임워크**: Fiber v2.52.9
- **패턴**: Bulkhead (채널 기반 세마포어)
- **테스트**: Go 표준 `testing` 패키지
- **동시성**: 리소스 격리를 위한 Go 채널

## 📚 학습 성과

이 프로젝트를 통해 다음을 배울 수 있습니다:

1. **시스템 탄력성**: 연쇄 장애를 방지하는 방법
2. **리소스 격리**: 서비스별 독립적인 리소스 풀
3. **점진적 성능 저하**: 크래시 대신 초과 부하를 거부
4. **부하 테스트**: 스트레스 하에서 동시성 제한 검증
5. **Go 동시성**: 세마포어로서 채널의 실용적 활용

## 🤝 기여하기

이 프로젝트는 Bulkhead 패턴을 시연하는 교육용 프로젝트입니다. 다음과 같은 개선을 환영합니다:

- 더 정교한 bulkhead 설정 추가
- 메트릭 및 모니터링 구현
- Circuit Breaker 패턴 통합
- 테스트 커버리지 개선

## 📖 참고 자료

- [탄력성 패턴](https://docs.microsoft.com/en-us/azure/architecture/patterns/bulkhead)
- [Go Fiber 문서](https://docs.gofiber.io/)
- [Go에서의 동시성](https://go.dev/blog/pipelines)

## 📝 라이센스

이 프로젝트는 오픈소스이며 교육 목적으로 사용 가능합니다.
