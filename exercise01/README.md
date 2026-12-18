# Exercise 01 — Unit Test พื้นฐาน

> เฉลยของข้อนี้อยู่ใน `exercise02/service/user_service_test.go` ควรเปิดดูหลังจากลองทำ Exercise 01 แล้ว

## เป้าหมาย

ฝึกเขียน unit test ชุดแรกด้วยโครงสร้าง Arrange–Act–Assert, subtest และ table-driven test โดยยังไม่ต้องเชื่อมต่อ repository หรือ database

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `user_service.go` | มี business logic และ function ที่ต้องทดสอบ |
| `user_service_test.go` | โครง test ที่ต้องเติมให้สมบูรณ์ |

## โจทย์

### 1. `isValidEmail`

เติม test สำหรับ email ที่ถูกต้องและไม่ถูกต้อง พร้อมเพิ่ม edge case ที่เห็นว่าสำคัญ ผลลัพธ์ของ function เป็น `bool`

Function นี้เป็น unexported function หากต้องการเรียกโดยตรงจาก test ให้พิจารณาความแตกต่างระหว่าง package `exercise01` กับ `exercise01_test`

โครง test ปัจจุบันใช้ `exercise01_test` จึงเรียก unexported function โดยตรงไม่ได้ เลือกเปลี่ยน test เป็น package `exercise01` หรือเพิ่ม `export_test.go` ใน package `exercise01` เพื่อเปิด alias ให้ external test package โดยไม่ต้องเปลี่ยน production function เป็น exported

### 2. `validateAge`

เติม table-driven test โดยกำหนดช่วงอายุ `18–50` และครอบคลุมอย่างน้อย:

| กรณี | ผลลัพธ์ที่คาดหวัง |
| --- | --- |
| อายุอยู่ในช่วง | `nil` |
| อายุต่ำกว่า 18 | `ErrAgeTooLow` |
| อายุเท่ากับ 18 | `nil` |
| อายุเท่ากับ 50 | `nil` |
| อายุสูงกว่า 50 | `ErrAgeTooHigh` |

จุดสำคัญคือค่า minimum และ maximum เป็นค่าที่ผ่าน validation เพราะเงื่อนไขที่ผิดคือ “น้อยกว่า minimum” และ “มากกว่า maximum”

## สิ่งที่ควรสังเกต

- แต่ละ subtest ควรมี Arrange, Act และ Assert ชัดเจน
- ใช้ table-driven test ลด test code ที่ซ้ำกัน
- เปรียบเทียบ error จากตัวแปร sentinel เช่น `ErrAgeTooLow` และ `ErrAgeTooHigh` แทนการสร้าง error ใหม่โดยไม่จำเป็น

## วิธีรัน

รันจาก root ของ repository:

```bash
go test -v ./exercise01
```

โจทย์หลักอยู่ที่ `user_service_test.go`; ใช้ `user_service.go` สำหรับอ่านพฤติกรรมที่ต้องทดสอบ เมื่อทำเสร็จแล้วจึงเปรียบเทียบกับเฉลยใน Exercise 02

## สถานะเริ่มต้นและเกณฑ์สำเร็จ

Test ปัจจุบันยังไม่มี Act และ Assert จึงอาจรันผ่านทั้งที่ยังไม่ได้ทดสอบพฤติกรรมใด ถือว่าทำเสร็จเมื่อเรียก function จริงและตรวจผลครบทั้ง email และกรณีอายุในตาราง โดยไม่ต้องแก้ business logic

[กลับหน้าหลัก](../README.md) · [ถัดไป: Exercise 02](../exercise02/README.md)
