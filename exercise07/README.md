# Exercise 07 — Mockgen และ Gomock

> มีเฉลย Exercise 06 ด้วย handwritten `testify/mock` ส่วนโจทย์ใหม่คือสร้าง mock ด้วย `mockgen` และย้ายชุดทดสอบไปใช้ `gomock` เฉลยอยู่ใน Completed

## เป้าหมาย

ใช้ generator สร้าง implementation ของ interface และเรียนรู้การกำหนด expectation ด้วย `gomock` โดยเปรียบเทียบกับกรณีทดสอบเดิมจากข้อก่อนหน้า

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `repository/user_db.go` | interface และ directive `//go:generate` ที่เตรียมไว้ |
| `repository/mock_repository/user_db.go` | ไฟล์ที่จะได้หลัง generate; ยังไม่มีใน snapshot เริ่มต้น |
| `repository/mock_repository/user_repository.go` | เฉลย manual mock จาก TODO ใน Exercise 06 |
| `service/user_service_test.go` | test เดิมและ `TestRegisterUser_Contract` ที่ตั้ง expectation ของ manual mock ภายในแต่ละ subtest |

## เฉลยจาก Exercise 06

`userRepositoryMock` ใน `repository/mock_repository/user_repository.go` ฝัง `testifymock.Mock`, เรียก `Called` ในแต่ละ method และรองรับ nil pointer return สร้างผ่าน `NewUserRepositoryMock()` ส่วน subtest ใช้ `On`, `Return`, `Once` และ cleanup ตรวจ expectation/จำนวนครั้ง รวมถึงเส้นทางที่ไม่ควรเรียก repository

## เตรียมเครื่องมือ

บทเรียนนี้เลือก `go.uber.org/mock` เวอร์ชัน `v0.6.0` และ pin generator กับ runtime เป็นเวอร์ชันเดียวกันใน directive และ `go.mod` ไม่ต้องใช้เวอร์ชันล่าสุดเพื่อทำโจทย์

รันจาก root ของ repository:

```bash
go generate ./exercise07/repository
```

Directive ใช้ `go run go.uber.org/mock/mockgen@v0.6.0` จึงไม่ต้องติดตั้ง binary หรือแก้ PATH และจะดาวน์โหลดเครื่องมือเมื่อรันครั้งแรก หากต้องการลองติดตั้ง binary แยก สามารถใช้:

```bash
go install go.uber.org/mock/mockgen@v0.6.0
```

คำสั่ง `go install` ติดตั้ง binary ใน `GOBIN` หรือ `GOPATH/bin` แต่ directive ของบทเรียนยังใช้ `go run` ที่ pin เวอร์ชันอยู่ `go generate` ทำงานจาก directory ของไฟล์ที่มี directive ดังนั้น source/destination เป็น path เทียบกับ `repository/` และไม่ได้รันอัตโนมัติด้วย `go test`

## โจทย์และวิธีทำ

1. รัน handwritten mock tests เพื่อดูผลก่อนเปลี่ยน จากนั้น generate และอ่านส่วน constructor, `EXPECT()` และ recorder ของ mock ที่ได้
2. ใน `TestRegisterUser_Contract` เปลี่ยนการสร้าง manual mock เป็น `ctrl := gomock.NewController(t)` และ `mock_repository.NewMockIUserRepository(ctrl)` ใหม่ต่อ subtest โดย import path ต้องเป็นของ `exercise07`
3. เปลี่ยน `On` เป็น `EXPECT().GetUserByEmail(...)` หรือ `EXPECT().CreateUser(...)` แล้วกำหนด `Return` และ `Times` จาก test case
4. ใช้ `gomock.Eq` ตรวจ email และ `model.User` ส่วน `gomock.Any` ใช้เฉพาะ argument ที่ไม่ใช่ประเด็นของ test
5. ตรวจ method ที่ต้องไม่ถูกเรียกด้วย `Times(0)` หรือไม่ตั้ง expectation ซึ่ง gomock จะรายงาน unexpected call หาก service เรียกเข้ามา อย่าใช้ `AnyTimes` เพื่อหลบจำนวนครั้งที่ผิด
6. สำหรับเส้นทางที่ค้นหาแล้วสร้าง ให้ลอง `gomock.InOrder` ตรวจลำดับ เพราะการค้นหา email ซ้ำต้องเกิดก่อนสร้าง user ไม่ต้องกำหนดลำดับให้ method ที่ไม่มีความสัมพันธ์กัน
7. ลบไฟล์ manual mock `repository/mock_repository/user_repository.go` เมื่อเปลี่ยน test ไปใช้ generated mock ครบแล้วและลบ TODO skip `TestRegisterUser_GeneratedMock` โดยคงชุดกรณีทดสอบเดิม ไม่ต้องเปลี่ยน production code

`NewController(t)` ลงทะเบียน cleanup เพื่อตรวจ expectation เมื่อจบ test จึงไม่ต้องเรียก `Finish` ซ้ำในตัวอย่างนี้

## วิธีรันและเกณฑ์สำเร็จ

```bash
go test -v ./exercise07/...
go test -v ./exercise07/service -run TestRegisterUser_Contract
```

สถานะเริ่มต้น handwritten tests ผ่านและโจทย์ generated mock ถูก skip ถือว่าทำเสร็จเมื่อไม่มี TODO skip, generated mock ถูกใช้งานจริง และทุกกรณีตรวจ argument/จำนวนครั้งได้เหมือนข้อ 06 ให้เก็บไฟล์ generated ไว้ใน repository และ generate ใหม่เมื่อ interface เปลี่ยน โดยไม่แก้ไฟล์นั้นด้วยมือ

เอกสารอ้างอิง: [mockgen และ GoMock](https://github.com/uber-go/mock), [gomock API](https://pkg.go.dev/go.uber.org/mock/gomock)

[ก่อนหน้า: Exercise 06](../exercise06/README.md) · [กลับหน้าหลัก](../README.md) · [ถัดไป: Completed](../completed/README.md)
