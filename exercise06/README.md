# Exercise 06 — Manual Mock

> มีเฉลย Exercise 05: `TestRegisterUser_DuplicateEmail` ด้วย `StubDuplicateEmailRepository` แยกจาก success stub โจทย์ข้อนี้คือเขียน manual mock ด้วย `testify/mock` เฉลยอยู่ใน Exercise 07

## เป้าหมาย

ลดการสร้าง stub แยกหลายชนิด และตรวจว่า service เรียก repository ด้วย argument และจำนวนครั้งที่ถูกต้อง โดยเขียน implementation ของ mock เอง ไม่ใช้ mockgen

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `service/user_service_test.go` | เฉลย stub จากข้อ 05 ชุดกรณีทดสอบ และโครงโจทย์ manual mock ทั้งหมด |
| `repository/mock_repository/user_repository.go` | package `mock_repository` ที่เตรียม struct และ method พร้อม TODO สำหรับเติม manual mock |
| `repository/user_db.go` | interface; เมื่อ lookup ไม่มี error ต้องคืน user ที่ไม่ใช่ nil โดย user ว่างหมายถึงไม่พบข้อมูล |

## โจทย์และวิธีทำ

1. รันชุดกรณีเริ่มต้นด้วย stub ก่อน แล้วเปิด `repository/mock_repository/user_repository.go` ซึ่งเตรียม `userRepositoryMock` ที่ฝัง `testifymock.Mock` และ implement `repository.IUserRepository` ไว้แล้ว โดยสร้างผ่าน `NewUserRepositoryMock()` เพราะ struct เป็น unexported ชื่อ alias `testifymock` ใช้แยกจาก package `mock_repository` ของบทเรียน
2. เติม TODO ในแต่ละ method แทน `panic`: เรียก `m.Called(...)` ตรวจ nil ก่อนแปลงค่ากลับเป็น `*model.User` และใช้ `args.Error(index)` สำหรับ error
3. ใน `TestRegisterUser_Contract` import package `go-unit-test-101/exercise06/repository/mock_repository` แล้วเปลี่ยนการสร้าง `RegistrationStub` เป็น `mock_repository.NewUserRepositoryMock()` ใหม่ต่อ subtest เรียก `repo.Test(t)` แล้วตั้งค่า `On(...).Return(...).Once()` ตามกรณี
4. ระบุ context, email และ `model.User{Email: tc.email, Age: tc.age}` ที่คาดหวัง เพื่อจับการส่ง argument ผิด
5. ใช้ `t.Cleanup` เรียก `AssertExpectations` และ `AssertNumberOfCalls` พร้อม `AssertNotCalled` สำหรับเส้นทางที่ต้องไม่เรียก method โดย import `github.com/stretchr/testify/mock` ด้วย alias `testifymock` แล้วใช้ `testifymock.Anything` ใน assertion การไม่เรียกเพื่อครอบคลุม argument ทุกรูปแบบ
6. ลบ TODO skip `TestRegisterUser_HandwrittenMock` เมื่อทำครบ โดยคงผลลัพธ์ของ test cases และ production code เดิม

ตัวอย่าง expectation:

```go
repo.On("GetUserByEmail", ctx, email).Return(&model.User{}, nil).Once()
```

| กรณี | GetUserByEmail | CreateUser |
| --- | --- | --- |
| email ไม่ถูกต้อง หรืออายุผิดช่วง | 0 | 0 |
| lookup error | 1 | 0 |
| พบ email ซ้ำ | 1 | 0 |
| success รวมอายุ 18/50 | 1 | 1 |
| create error | 1 | 1 |

## วิธีรันและเกณฑ์สำเร็จ

รันจาก root ของ repository:

```bash
go test -v ./exercise06/...
go test -v ./exercise06/service -run TestRegisterUser_Contract
```

สถานะเริ่มต้น stub tests ผ่านและโจทย์ manual mock ถูก skip ถือว่าทำเสร็จเมื่อไม่มี TODO skip และชุดกรณีเดิมผ่านด้วย manual mock ที่ตรวจ argument จำนวนครั้ง และการไม่เรียก method ได้ครบ

Package `mock_repository` เริ่มต้น compile ได้ แต่ method ยัง panic เพื่อระบุว่ายังไม่ได้ทำ TODO จึงต้องเติม implementation ก่อนนำมาใช้แทน stub ใน test

เอกสารอ้างอิง: [testify/mock](https://pkg.go.dev/github.com/stretchr/testify/mock)

[ก่อนหน้า: Exercise 05](../exercise05/README.md) · [กลับหน้าหลัก](../README.md) · [ถัดไป: Exercise 07](../exercise07/README.md)
