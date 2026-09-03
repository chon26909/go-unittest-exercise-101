# Exercise 01 — เขียน Unit Test ให้ UserService

## เป้าหมาย

ฝึกเขียน unit test สำหรับ `UserService.CreateUser` โดยใช้ **Mock Repository** เพื่อทดสอบ business logic โดยไม่ต้องมี database จริง

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์                          | ความหมาย                                              |
| ----------------------------- | ----------------------------------------------------- |
| `user.go`                     | business logic ของ Service (ห้ามแก้)                  |
| `mock_repository.go`          | Mock ของ `IUserRepository` ให้พร้อมใช้                |
| `user_service_test.go`        | ช่องให้เติม test (TODO(student))                       |
| `user_repository.go` (bonus)  | repo stub ฉบับเขียนเอง ถ้าอยากลอง                      |

## Business logic ที่ต้องทดสอบ: `CreateUser`

```
1. email ไม่ valid (เช่น "abc")        -> ErrInvalidEmail
2. age < config.MinimumAge (18)        -> ErrAgeTooLow
3. age > config.MaximumAge (50)        -> ErrAgeTooHigh
4. email ซ้ำ (GetUserByEmail คืน user) -> errors.New("email already exist")
5. repository คืน error                -> ส่ง error นั้นกลับมา
6. ทุกอย่างผ่าน                        -> nil
```

## วิธีใช้ Mock

```go
repo := NewMockUserRepository()

// GetUserByEmail คืน "ไม่มี user" (nil, nil)
repo.On("GetUserByEmail", mock.Anything, "test@mail.com").Return(nil, nil)

// CreateUser สำเร็จ ไม่มี error
repo.On("CreateUser", mock.Anything, mock.Anything).Return(nil)

// ถ้าอยาก simulate email ซ้ำ
repo.On("GetUserByEmail", mock.Anything, "test@mail.com").
    Return(&User{Email: "test@mail.com", Age: 20}, nil)

// ถ้าอยาก simulate repository ทำงานผิดพลาด
repo.On("CreateUser", mock.Anything, mock.Anything).
    Return(errors.New("db down"))
```

## ตัวอย่างโครงสร้าง test

```go
svc := NewUserService(DefaultConfig(), repo)   // Arrange
err := svc.CreateUser(ctx, email, age)      // Act
assert.NoError(t, err)                      // Assert
```

## วิธีรัน test

```bash
go test -v ./exercise01/
```

ก่อนส่ง ตรวจให้ผ่าน:

```bash
go test ./...
```

## ตาราง test case ที่ควรครอบคลุม

| # | Scenario            | Arrange หลัก                                                            | Assert           |
| - | ------------------- | ----------------------------------------------------------------------- | ---------------- |
| 1 | success             | `GetUserByEmail` คืน `(nil, nil)`                                        | `err == nil`     |
| 2 | email invalid       | -                                                                       | `ErrInvalidEmail`  |
| 3 | age too low         | -                                                                       | `ErrAgeTooLow`     |
| 4 | age too high        | -                                                                       | `ErrAgeTooHigh`    |
| 5 | email duplicate     | `GetUserByEmail` คืน `&User{...}`                                        | `"email already exist"` |
| 6 | repo error          | `CreateUser` คืน `errors.New("db down")`                                 | error ตัวเดียวกัน |

คำแนะนำ: กำหนดตัวแปรจัดฉาก (input, mock, expected) เป็น block เดียวกัน
แล้วใช้ Helper เช่น `DefaultConfig()` กับ `NewMockUserRepository()` ให้เป็นนิสัย
(จะเห็น pattern เดียวกันในข้อสอบจริง)