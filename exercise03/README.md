# Exercise 03 — Test Suite และ Dependency ที่ควบคุมไม่ได้

> โฟลเดอร์นี้มีเฉลยของ Exercise 02 โดยแก้การตรวจ error และจัด test เป็น suite แล้ว โจทย์ใหม่คือ `TestAvailableRegistrationAiPassport`; เฉลยอยู่ใน Exercise 04

## เป้าหมาย

ศึกษาการจัดกลุ่ม test ของ `UserService` ด้วย `testify/suite` และ shared setup จากเฉลยก่อนหน้า แล้วทดลองทดสอบ method ที่อ้างอิงเวลาปัจจุบันจาก `time.Now()` ภายใน เพื่อค้นหาว่า dependency ที่ควบคุมไม่ได้ทำให้ unit test ยากอย่างไร

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `service/user_service.go` | มี validation และ logic ตรวจเวลาลงทะเบียน |
| `service/export_test.go` | เปิด alias ของ unexported validation functions เฉพาะตอน test |
| `service/user_service_test.go` | ตัวอย่าง `suite.Suite`, `SetupSuite` และ test ที่ต้องเติม |
| `config/config.go` | กำหนดอายุ `18–50` และช่วงเวลาลงทะเบียน `09:00:00–10:00:00` ใน test |
| `repository/user_db.go` | interface ที่ constructor ของ service ต้องการ |

## แนวคิดของ Test Suite

`UserServiceTestSuite` ฝัง `suite.Suite` และใช้ `SetupSuite` เตรียม config ร่วมกันหนึ่งครั้ง ก่อนให้ `suite.Run` ค้นหา method ที่ขึ้นต้นด้วย `Test`

ในแต่ละ test ยังสามารถใช้ `s.T().Run(...)` เพื่อสร้าง subtest และใช้ assertion ผ่าน `s.NoError`, `s.EqualError` หรือ `s.Assert()` ได้

## โจทย์

1. เปรียบเทียบ `TestValidateAge` กับ Exercise 02 เพื่อดูวิธีแก้ error assertion
2. ศึกษาการย้าย test ของ email และ age validation เข้ามาอยู่ใน suite
3. เติม `TestAvailableRegistrationAiPassport`
4. สร้าง dependency ที่ทำให้เรียก `NewUserService` ได้ โดยไม่ต้องมี database จริง
5. วิเคราะห์ว่าทำไม test ช่วง `09:00:00–10:00:00` จึงควบคุมผลลัพธ์ได้ยาก เมื่อ method เรียก `time.Now()` เอง

## พฤติกรรมของช่วงเวลา

- เวลาเริ่มต้นถือว่าเปิดให้ลงทะเบียน
- เวลาหลังจุดเริ่มต้นและก่อนเวลาสิ้นสุดถือว่าเปิด
- เวลาสิ้นสุดและเวลานอกช่วงถือว่าปิด
- config เวลาที่ parse ไม่ได้ต้องคืน error

Exercise นี้เน้นให้เห็นปัญหา testability ก่อน ส่วน Exercise 04 จะแสดงเฉลยด้วยการทำให้ test กำหนดเวลาเองได้

## วิธีรัน

```bash
go test -v ./exercise03/...
```

เริ่มจากเติม test และบันทึกข้อจำกัดที่พบ โดยยังไม่ควรเปิด Exercise 04 จนกว่าจะได้ลองออกแบบแนวทางควบคุมเวลาด้วยตัวเอง
