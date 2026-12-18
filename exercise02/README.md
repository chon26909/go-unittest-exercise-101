# Exercise 02 — External Test Package และ Error Assertion

> โฟลเดอร์นี้มีเฉลยของ Exercise 01 แล้ว ส่วนโจทย์ใหม่คือวิเคราะห์ test ที่ยัง fail เรื่องการเปรียบเทียบ error เฉลยอยู่ใน Exercise 03

## เป้าหมาย

ตรวจเฉลยของ validation test จาก Exercise 01 ในโครงสร้างโปรเจกต์ที่แยก `config`, `model`, `repository` และ `service` จากนั้นฝึกเขียน test จาก package ภายนอก (`service_test`) และเลือก error assertion ให้ถูกต้อง

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `service/user_service.go` | มี `isValidEmail` และ `validateAge` ที่ต้องทดสอบ |
| `service/export_test.go` | เปิด alias ของ unexported function ให้ test เรียกใช้ได้ และถูก compile เฉพาะตอน test |
| `service/user_service_test.go` | มี subtest และ table-driven test สำหรับศึกษาและปรับแก้ |
| `config/config.go` | นิยาม configuration ของอายุและช่วงเวลาลงทะเบียน |
| `model/user.go` | นิยามข้อมูล user |
| `repository/*.go` | นิยาม interface ของ dependency ที่ service ใช้งาน |

## โจทย์

1. รัน test ของ exercise นี้และอ่าน failure ที่เกิดขึ้น
2. ตรวจ test ของ `isValidEmail` ว่าครอบคลุมทั้ง valid และ invalid email
3. ตรวจ table-driven test ของ `validateAge` ให้ครอบคลุมค่าปกติ ค่าต่ำ/สูงเกินกำหนด และ boundary `18`, `50`
4. เลือก assertion สำหรับ error ให้ตรงกับสิ่งที่ต้องการตรวจ

## ประเด็นสำคัญเรื่อง Error

`errors.New("ข้อความเดียวกัน")` สองครั้งสร้าง error คนละค่า แม้ข้อความจะเหมือนกัน ดังนั้น:

- ใช้ `assert.ErrorIs` เมื่อต้องการตรวจ sentinel error เดียวกันหรือ error chain
- ใช้ `assert.EqualError` เมื่อต้องการตรวจเฉพาะข้อความ
- ในกรณีนี้สามารถเทียบกับ `service.ErrAgeTooLow` และ `service.ErrAgeTooHigh` ซึ่งเป็น sentinel error จาก production code

เป้าหมายของข้อนี้คือเข้าใจเหตุผลที่ test fail และแก้เฉพาะ assertion/expected value ใน test ไม่ใช่แก้ business logic เมื่อทำเสร็จแล้วให้เทียบกับ `TestValidateAge` ใน Exercise 03

## วิธีรัน

รันจาก root ของ repository:

```bash
go test -v ./exercise02/...
```

แก้เฉพาะไฟล์ test; ไม่ต้องแก้ไฟล์ใต้ `config/`, `model/`, `repository/` หรือ `service/user_service.go`

## สถานะเริ่มต้นและเกณฑ์สำเร็จ

`TestValidateAge` ใช้ `assert.ErrorIs` เทียบกับ error ที่สร้างใหม่ ทำให้กรณีอายุ 17 และ 51 ไม่ผ่าน ถือว่าทำเสร็จเมื่อ test ทุกกรณีผ่านและอธิบายได้ว่าการตรวจ sentinel error ต่างจากการตรวจข้อความอย่างไร โดยกรณีที่คาดว่าไม่มี error ควรตรวจด้วย `assert.NoError`

เฉลยใน Exercise 03 ใช้ `NoError` สำหรับกรณีสำเร็จและ `EqualError` สำหรับข้อความ error ส่วน `featureFlagRepo` ที่มีใน constructor ของ snapshot นี้ยังไม่เกี่ยวกับโจทย์ validation และไม่ต้องสร้าง service เพื่อเรียก alias ใน `export_test.go`

[ก่อนหน้า: Exercise 01](../exercise01/README.md) · [กลับหน้าหลัก](../README.md) · [ถัดไป: Exercise 03](../exercise03/README.md)
