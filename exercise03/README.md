# Exercise 03 — Test Suite, Dummy และ Dependency เรื่องเวลา

> โฟลเดอร์นี้มีเฉลยของ Exercise 02 โดยแก้การตรวจ error และจัด test เป็น suite แล้ว โจทย์ใหม่คือ `TestAvailableRegistrationAiPassport`; เฉลยอยู่ใน Exercise 04

## เป้าหมาย

ศึกษาการจัดกลุ่ม test ของ `UserService` ด้วย `testify/suite` และ shared setup จากเฉลยก่อนหน้า แล้วทดลองทดสอบ method ที่อ้างอิงเวลาปัจจุบันจาก `time.Now()` ภายใน เพื่อค้นหาว่า dependency ที่ควบคุมไม่ได้ทำให้ unit test ยากอย่างไร

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `service/user_service.go` | มี validation และ logic ตรวจเวลาลงทะเบียน |
| `service/export_test.go` | เปิด alias ของ unexported validation functions เฉพาะตอน test |
| `service/user_service_test.go` | ตัวอย่าง `suite.Suite`, `SetupSuite` และ test ที่ต้องเติม |
| `config/config.go` | นิยาม config; ค่าอายุ `18–50` และเวลา `09:00:00–10:00:00` ถูกกำหนดใน `SetupSuite` ของไฟล์ test |
| `repository/user_db.go` | interface ที่ constructor ของ service ต้องการ |

## แนวคิดของ Test Suite

`UserServiceTestSuite` ฝัง `suite.Suite` และใช้ `SetupSuite` เตรียม config ร่วมกันหนึ่งครั้ง ก่อนให้ `suite.Run` ค้นหา method ที่ขึ้นต้นด้วย `Test`

ในแต่ละ test ยังสามารถใช้ `s.T().Run(...)` เพื่อสร้าง subtest และใช้ assertion ผ่าน `s.NoError`, `s.EqualError` หรือ `s.Assert()` ได้

## โจทย์

1. เปรียบเทียบ `TestValidateAge` กับ Exercise 02 เพื่อดูวิธีแก้ error assertion
2. ศึกษาการย้าย test ของ email และ age validation เข้ามาอยู่ใน suite
3. เติม `TestAvailableRegistrationAiPassport`
4. สร้าง `DummyUserRepository` ที่ implement `repository.IUserRepository` เพื่อให้เรียก `NewUserService` ได้ โดยไม่ต้องมี database จริง
5. วิเคราะห์ว่าทำไม test ช่วง `09:00:00–10:00:00` จึงควบคุมผลลัพธ์ได้ยาก เมื่อ method เรียก `time.Now()` เอง

Constructor ของข้อนี้คือ `NewUserService(cfg, userRepo)` และ method คืน `(bool, error)` ต่างจาก Exercise 02 ที่มี feature flag dependency และคืนเฉพาะ `bool` ใช้ dummy ที่ implement `repository.IUserRepository` เพื่อเติม dependency โดยไม่เชื่อมต่อ database

## ทำไมต้องใช้ Dummy Repository

Constructor ต้องรับ `IUserRepository` แต่ `AvailableRegistrationAiPassport` ไม่ได้เรียก repository จึงใช้ dummy เติม dependency ให้สร้าง service ได้ โดยไม่ต้องกำหนดพฤติกรรมสำหรับการค้นหาหรือสร้าง user

สร้าง `DummyUserRepository` ในไฟล์ test และ implement ทั้ง `GetUserByEmail` กับ `CreateUser` ให้ครบตาม interface ค่าที่คืนจาก method เหล่านี้ไม่ใช่ประเด็นของ time test เพราะไม่ควรถูกเรียกในพฤติกรรมที่กำลังทดสอบ ส่วน stub ใน Exercise 04 จะใช้กำหนดผลลัพธ์ของ repository ที่ service เรียกจริง

## พฤติกรรมของช่วงเวลา

- เวลาเริ่มต้นถือว่าเปิดให้ลงทะเบียน
- เวลาหลังจุดเริ่มต้นและก่อนเวลาสิ้นสุดถือว่าเปิด
- เวลาสิ้นสุดและเวลานอกช่วงถือว่าปิด
- config เวลาที่ parse ไม่ได้ต้องคืน error

Exercise นี้เน้นให้เห็นปัญหา testability ก่อน ส่วน Exercise 04 จะแสดงเฉลยด้วยการทำให้ test กำหนดเวลาเองได้

## วิธีรัน

รันจาก root ของ repository:

```bash
go test -v ./exercise03/...
```

เริ่มจากเติม test และบันทึกข้อจำกัดที่พบ โดยยังไม่ควรเปิด Exercise 04 จนกว่าจะได้ลองออกแบบแนวทางควบคุมเวลาด้วยตัวเอง

## สถานะเริ่มต้นและเกณฑ์สำเร็จ

Validation tests มี assertion แล้ว แต่ `TestAvailableRegistrationAiPassport` ยังไม่มี Act และ Assert จึงอาจรันผ่านทั้งที่ยังไม่ได้ตรวจช่วงเวลา ถือว่าทำครบเมื่อเติมการเรียก method ตรวจผลและ error พร้อมอธิบายได้ว่าทำไมการคาดหวัง `true` แบบตายตัวจึงใช้ไม่ได้ทุกเวลาที่รัน

ข้อนี้เริ่มจากเติม test เพื่อสำรวจข้อจำกัด ส่วนแนวทางปรับ production code ให้รับเวลาจาก caller อยู่ใน Exercise 04

[ก่อนหน้า: Exercise 02](../exercise02/README.md) · [กลับหน้าหลัก](../README.md) · [ถัดไป: Exercise 04](../exercise04/README.md)
