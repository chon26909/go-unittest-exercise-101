# Exercise 04 — เฉลย Time Test และโจทย์ Repository Stub

> โฟลเดอร์นี้มีเฉลยของ Exercise 03 โดยส่งเวลาเข้า method และใช้ dummy repository แล้ว โจทย์ใหม่คือเขียน test กรณีลงทะเบียนสำเร็จด้วย stub; เฉลยอยู่ใน Exercise 05

## เป้าหมาย

ศึกษาวิธีทำ time-based test ให้ได้ผลเดิมทุกครั้งจากเฉลยของ Exercise 03 จากนั้นฝึกสร้าง repository stub เพื่อทดสอบ `RegisterNewUser` โดยไม่ใช้ database จริง

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `service/user_service.go` | รับเวลาจาก caller และมี `RegisterNewUser` สำหรับโจทย์ใหม่ |
| `service/user_service_test.go` | มีเฉลย time-based test และ `DummyUserRepository` |
| `config/config.go` | เก็บช่วงเวลาเปิด–ปิดและช่วงอายุ |
| `repository/user_db.go` | interface ที่ dummy และ stub ต้อง implement |

## เฉลยจาก Exercise 03

`AvailableRegistrationAiPassport` รับ `now time.Time` จาก caller จึงกำหนดเวลาใน test ได้ และมี test ครอบคลุมทั้งช่วงที่เปิด/ปิดกับ parse error โดยใช้ `DummyUserRepository` เติม dependency ที่ method นี้ไม่ได้เรียกใช้งาน

กรณีที่ควรศึกษาและเพิ่มเป็น boundary cases ได้แก่:

| กรณี | ผลลัพธ์ |
| --- | --- |
| ตรงเวลาเริ่มต้น | `true`, ไม่มี error |
| อยู่ภายในช่วง | `true`, ไม่มี error |
| ก่อนเวลาเริ่มต้น | `false`, ไม่มี error |
| ตรงเวลาสิ้นสุด | `false`, ไม่มี error |
| หลังเวลาสิ้นสุด | `false`, ไม่มี error |
| `AvailableFrom` ผิดรูปแบบ | `false` และมี parse error |
| `AvailableTo` ผิดรูปแบบ | `false` และมี parse error |

เวลาใน config ใช้รูปแบบ `HH:MM:SS` เช่น `09:00:00`

## ทบทวน Dummy จาก Exercise 03

`DummyUserRepository` ในข้อนี้เป็นเฉลยของโจทย์เติม dependency ใน Exercise 03: constructor ต้องรับ `IUserRepository` แต่ method ตรวจช่วงเวลาไม่ได้เรียก repository ส่วนโจทย์ใหม่ของ Exercise 04 คือ stub ที่กำหนดค่าตอบกลับให้ method ลงทะเบียนนำไปใช้จริง

การกำหนดวันและเวลาแบบตายตัวด้วย `time.Date` ทำให้ test ไม่ขึ้นกับเวลาที่เครื่องกำลังรันอยู่ และไม่เกิด flaky test จาก `time.Now()`

## โจทย์ของ Exercise 04

เขียน unit test กรณี `RegisterNewUser` สำเร็จ โดย:

1. สร้าง stub ที่ implement `repository.IUserRepository`
2. ให้ `GetUserByEmail` คืน `&model.User{}, nil` เพื่อแทนกรณีไม่พบ user ตาม contract ของบทเรียนนี้
3. ให้ `CreateUser` สำเร็จโดยคืน `nil`
4. สร้าง service ด้วย config และ stub
5. เรียก `RegisterNewUser` ด้วย email/age ที่ถูกต้อง แล้วตรวจว่าไม่คืน error

หากต้องการทำเพิ่ม ให้ stub บันทึก `model.User` ที่ได้รับ เพื่อตรวจว่า service ส่ง email และ age ไปยัง `CreateUser` ถูกต้อง

## วิธีรัน

รันจาก root ของ repository:

```bash
go test -v ./exercise04/...
```

เพิ่ม test ในไฟล์ test โดยยังไม่ต้องแก้ production code แล้วเปรียบเทียบผลและแนวทางสร้าง stub กับ Exercise 05

## สถานะเริ่มต้นและเกณฑ์สำเร็จ

Test เดิมครอบคลุมเวลาในช่วง ก่อนเปิด และ parse error ของเวลาเริ่ม/สิ้นสุด แต่ยังไม่มี test ของ `RegisterNewUser` ถือว่าทำโจทย์ครบเมื่อเพิ่ม success test ด้วย stub ที่คืน `&model.User{}, nil` คาดหวัง `NoError` และอธิบาย error ที่เกิดจากเงื่อนไขตรวจ email ซ้ำได้ test ใหม่นี้จะยังไม่ผ่านใน snapshot นี้ ให้ดูการแก้ไขใน Exercise 05 โดยไม่เปลี่ยน stub ให้คืน nil เพื่อทำให้ test ผ่าน

ใน Exercise 05 method ลงทะเบียนเปลี่ยนชื่อเป็น `RegisterUser` และมีเฉลย success test ด้วย stub จากนั้นให้เพิ่ม test email ซ้ำด้วย stub แยกอีกตัวเพื่อเห็นโค้ดที่ต้องเพิ่มสำหรับแต่ละ case ส่วน manual mock เป็นโจทย์ของ Exercise 06

[ก่อนหน้า: Exercise 03](../exercise03/README.md) · [กลับหน้าหลัก](../README.md) · [ถัดไป: Exercise 05](../exercise05/README.md)
