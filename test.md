# Bulkhead Pattern 테스트 가이드

## 📋 개요

이 프로젝트는 Go Fiber 프레임워크에서 **Bulkhead Pattern(격벽 패턴)**을 구현하고 테스트합니다. Bulkhead 패턴은 시스템의 한 부분에서 발생한 장애가 다른 부분으로 전파되는 것을 방지하는 탄력성 패턴입니다.

### 핵심 개념
- **리소스 격리**: 각 API 엔드포인트가 독립적인 리소스 풀을 가짐
- **동시성 제한**: 세마포어를 사용한 동시 요청 수 제한
- **장애 격리**: 한 API의 과부하가 다른 API에 영향을 주지 않음

## 🏗️ 구현된 엔드포인트

| 엔드포인트 | 동시성 제한 | 처리 시간 | 목적 |
|-----------|------------|-----------|------|
| `/api/slow` | 3개 | 5초 | 느린 작업 시뮬레이션 |
| `/api/fast` | 10개 | 100ms | 빠른 작업 시뮬레이션 |
| `/health` | 제한 없음 | 즉시 | 헬스체크 |

## 📁 테스트 파일 구조

```
test/
├── helpers_test.go      # 테스트 유틸리티 및 공통 함수
├── simple_test.go       # 기본 bulkhead 동작 테스트
├── integration_test.go  # 통합 테스트 시나리오
└── load_test.go        # 부하 테스트 및 성능 측정
```

### helpers_test.go
- `makeParallelRequests()`: 병렬 HTTP 요청 생성
- `analyzeResponses()`: 응답 통계 분석
- `assertBulkheadBehavior()`: Bulkhead 동작 검증
- `waitForServerReady()`: 서버 시작 대기
- `startTestServer()`, `stopTestServer()`: 테스트 서버 관리

### simple_test.go
**테스트 항목:**
- ✅ Fast API가 10개까지만 동시 처리하는지 검증
- ✅ Slow API가 3개까지만 동시 처리하는지 검증
- ✅ 두 API가 서로 독립적으로 작동하는지 검증

### integration_test.go
**테스트 시나리오:**
1. **TestSlowAPIBulkhead**: Slow API 격벽 제한 테스트
2. **TestFastAPIBulkhead**: Fast API 격벽 제한 테스트
3. **TestIsolationBetweenAPIs**: API 간 격리 테스트
4. **TestRecoveryAfterLoad**: 부하 후 시스템 복구 테스트

### load_test.go
**부하 테스트:**
- **TestConcurrentLoad**: 100개 동시 요청 처리
- **TestSustainedLoad**: 10초간 지속적인 부하 테스트
- **BenchmarkBulkheadThroughput**: 처리량 벤치마크
- **TestBulkheadPerformanceComparison**: 엔드포인트별 성능 비교

## 🚀 테스트 실행 방법

### 1. 모든 테스트 실행
```bash
cd test
go test -v
```

### 2. 특정 테스트 파일 실행
```bash
# 간단한 테스트만 (integration_test.go 필요 - startTestServer 함수 포함)
go test -v simple_test.go helpers_test.go integration_test.go

# 통합 테스트만
go test -v integration_test.go helpers_test.go

# 부하 테스트만 (integration_test.go 필요 - startTestServer 함수 포함)
go test -v load_test.go helpers_test.go integration_test.go
```

### 3. 특정 테스트 함수 실행
```bash
# 격리 테스트만
go test -v -run TestIsolationBetweenAPIs

# Fast API 테스트만
go test -v -run TestFastAPI
```

### 4. 벤치마크 실행
```bash
go test -bench=. -benchtime=10s
```

## 📊 예상 결과

### ✅ 정상 동작 시 출력 예시

```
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
  Max Duration: 5.1s

=== RUN   TestSimpleBulkhead/Isolation_Test
Fast API while Slow API is saturated:
  Success: 5
  Rejected: 0
✅ Isolation verified
```

### 🔍 Bulkhead 패턴 검증 포인트

#### 1. **동시성 제한 확인**
- Fast API: 15개 요청 → 10개 성공, 5개 거부 (429)
- Slow API: 5개 요청 → 3개 성공, 2개 거부 (429)

#### 2. **격리 확인**
- Slow API가 포화 상태일 때도 Fast API는 정상 작동
- 각 API가 독립적인 세마포어 사용

#### 3. **복구 확인**
- 부하가 제거된 후 시스템이 정상 상태로 복구
- 새로운 요청을 다시 처리할 수 있음

## 🎯 테스트 통과 기준

| 테스트 | 통과 기준 |
|--------|----------|
| **동시성 제한** | 성공 요청 수 ≤ 설정된 제한값 |
| **거부 응답** | 초과 요청에 대해 429 상태 코드 반환 |
| **격리** | 한 API의 부하가 다른 API에 영향 없음 |
| **복구** | 부하 제거 후 정상 처리율 복원 |
| **성능** | Fast API < 1초, Slow API ≈ 5초 |

## 🛠️ 문제 해결

### 테스트가 실패하는 경우

1. **서버가 시작되지 않음**
   ```bash
   # 포트가 이미 사용 중인지 확인
   lsof -i :3000
   ```

2. **타이밍 문제**
   - Fast API에 100ms 지연이 있는지 확인
   - 서버 시작 대기 시간이 충분한지 확인

3. **경로 문제**
   ```bash
   # 프로젝트 루트에서 실행
   go test ./test/...
   ```

## 📈 부하 테스트 결과 해석

### 처리량 (Throughput)
```
📈 Throughput: 8.50 req/s
```
- Bulkhead 제한 내에서의 최대 처리 속도

### 거부율 (Rejection Rate)
```
📉 Rejection Rate: 33.3%
```
- 전체 요청 중 429로 거부된 비율
- 높을수록 더 많은 요청이 제한됨

### 응답 시간
```
⏱️ Avg Duration: 250ms
⏱️ Min Duration: 100ms
⏱️ Max Duration: 5.1s
```
- API별 처리 시간 특성 확인

## 💡 핵심 학습 포인트

1. **Bulkhead 패턴은 시스템 안정성을 높입니다**
   - 일부 서비스의 장애가 전체로 확산되지 않음

2. **적절한 제한값 설정이 중요합니다**
   - 너무 낮으면: 리소스 활용도 저하
   - 너무 높으면: 격리 효과 감소

3. **모니터링이 필수적입니다**
   - 429 응답 비율 추적
   - 각 bulkhead의 사용률 모니터링
