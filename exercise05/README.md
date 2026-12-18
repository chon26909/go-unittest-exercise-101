# Exercise 05 — Success และโจทย์ Email ซ้ำด้วย Stub แยก

> มีเฉลย Exercise 04: แก้เงื่อนไขตรวจ email ซ้ำให้ success test ผ่าน โจทย์ใหม่คือเพิ่ม test function สำหรับ email ซ้ำด้วย stub อีกตัว เฉลยอยู่ใน Exercise 06 ก่อนเริ่มโจทย์ manual mock

## เป้าหมาย

ฝึกสร้าง stub แยกตามพฤติกรรม โดยคง stub ของ success ไว้ แล้วเห็นโค้ดที่ต้องเพิ่มเมื่อมีหลาย case

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `service/user_service_test.go` | success test ที่ผ่านแล้ว และโครง `TestRegisterUser_DuplicateEmail` ให้เติม |
| `service/user_service.go` | เฉลยตรวจ email ซ้ำใน `RegisterUser` ซึ่งเปลี่ยนชื่อจาก `RegisterNewUser` |
| `repository/user_db.go` | interface ที่ stub ใหม่ต้อง implement |

## เฉลยบั๊กจาก Exercise 04

Stub ของ success คืน `&model.User{}` ซึ่งเป็น pointer ที่ไม่ใช่ nil แต่ไม่มี email เงื่อนไข `if userExist != nil` ใน Exercise 04 จึงมองว่า email ซ้ำ ข้อนี้แก้เป็น `if userExist.Email == email` ทำให้ `TestRegisterUser_Success` ผ่านแล้ว

Contract ของบทเรียนกำหนดว่าเมื่อ lookup ไม่มี error ต้องคืน user ที่ไม่ใช่ nil: ใช้ user ว่างเมื่อไม่พบข้อมูล และคืนข้อมูล user จริงเมื่อพบ email

## โจทย์และวิธีทำ

1. รัน `TestRegisterUser_Success` เพื่อยืนยันว่า success ผ่านด้วย `StubUserRepository` เดิม
2. สร้าง `StubDuplicateEmailRepository` แยกอีกตัวในไฟล์ test โดย implement `repository.IUserRepository` ให้ครบ
3. ให้ `GetUserByEmail` คืน user ที่มี email เดียวกับ email ที่ส่งมาลงทะเบียน พร้อม error เป็น nil
4. เติม `TestRegisterUser_DuplicateEmail` โดยสร้าง service ด้วย stub ใหม่ เรียก `RegisterUser` ด้วย email และอายุที่ถูกต้อง แล้วใช้ `assert.EqualError` ตรวจข้อความ `email already exist`
5. ลบ `t.Skip` เมื่อเติมครบ และรันทั้ง success กับ duplicate-email tests เพื่อยืนยันว่าไม่กระทบกัน

อย่าเปลี่ยน `StubUserRepository` เดิมให้คืน email ซ้ำ เพราะจะทำให้ success case เสีย และไม่ต้องเปลี่ยน production code หรือใช้ mock framework ในข้อนี้

## ทำไมบทถัดไปจึงใช้ Manual Mock

เพียงเพิ่ม case email ซ้ำก็ต้องมี stub อีก struct และ implement method ของ interface ซ้ำ เมื่อ case เพิ่มขึ้นจะมีโค้ดให้ดูแลมากขึ้น Exercise 06 จึงให้ต่อยอดด้วย manual mock เพื่อกำหนดผลลัพธ์และ expectation แยกแต่ละ case รวมถึงตรวจ argument และจำนวนครั้ง

## วิธีรันและเกณฑ์สำเร็จ

รันจาก root ของ repository:

```bash
go test -v ./exercise05/...
go test -v ./exercise05/service -run 'TestUserServiceTestSuite/TestRegisterUser'
```

เริ่มต้น success test ผ่าน ส่วน duplicate-email test ยัง skip ถือว่าทำครบเมื่อใช้ stub แยกอีกตัว ทดสอบ email ซ้ำผ่าน ลบ skip แล้ว และ success test ยังผ่าน

[ก่อนหน้า: Exercise 04](../exercise04/README.md) · [กลับหน้าหลัก](../README.md) · [ถัดไป: Exercise 06](../exercise06/README.md)
