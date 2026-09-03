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
| `repository/user_db.go` | interface ที่ dummy ต้อง implement |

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

## ทำไมต้องใช้ Dummy Repository

Constructor ต้องรับ `IUserRepository` แต่ method ตรวจช่วงเวลาไม่ได้เรียก repository เลย จึงใช้ `DummyUserRepository` ที่ implement interface แบบง่าย ๆ เพื่อให้สร้าง service ได้ โดย test ยังโฟกัสเฉพาะ time logic

การกำหนดวันและเวลาแบบตายตัวด้วย `time.Date` ทำให้ test ไม่ขึ้นกับเวลาที่เครื่องกำลังรันอยู่ และไม่เกิด flaky test จาก `time.Now()`

## โจทย์ของ Exercise 04

เขียน unit test กรณี `RegisterNewUser` สำเร็จ โดย:

1. สร้าง stub ที่ implement `repository.IUserRepository`
2. ให้ `GetUserByEmail` คืนผลว่าไม่พบ user และไม่มี error
3. ให้ `CreateUser` สำเร็จโดยคืน `nil`
4. สร้าง service ด้วย config และ stub
5. เรียก `RegisterNewUser` ด้วย email/age ที่ถูกต้อง แล้วตรวจว่าไม่คืน error

หากต้องการทำเพิ่ม ให้ stub บันทึก `model.User` ที่ได้รับ เพื่อตรวจว่า service ส่ง email และ age ไปยัง `CreateUser` ถูกต้อง

## วิธีรัน

```bash
go test -v ./exercise04/...
```

โจทย์ใหม่นี้ทำได้ในไฟล์ test โดยไม่ต้องแก้ production code เมื่อเสร็จแล้วจึงเปรียบเทียบแนวทางสร้าง stub กับ Exercise 05
