# Exercise 05 — Repository Stub และ Service Test

> โฟลเดอร์นี้มีเฉลยของ Exercise 04 ในรูป `StubUserRepository` และ test กรณีลงทะเบียนสำเร็จ พร้อมความเปลี่ยนแปลงใหม่ที่ทำให้ test พบ nil pointer panic ไม่มี Exercise 06 หรือเฉลยถัดไปใน repository นี้

## เป้าหมาย

ตรวจแนวทางใช้ stub จากเฉลยของ Exercise 04 แล้วฝึกทดสอบ `UserService.RegisterUser` เพิ่มเติม โดยใช้ผลจาก test วิเคราะห์ความไม่สอดคล้องระหว่าง contract ของ repository กับ service

## ไฟล์ที่เกี่ยวข้อง

| ไฟล์ | หน้าที่ |
| --- | --- |
| `service/user_service.go` | ตรวจ email, อายุ, email ซ้ำ และสร้าง user |
| `service/user_service_test.go` | มี `StubUserRepository` และ test กรณีลงทะเบียนสำเร็จ |
| `repository/user_db.go` | นิยาม `IUserRepository` ที่ stub ต้อง implement |
| `model/user.go` | นิยามข้อมูลที่ส่งเข้า repository |
| `config/config.go` | กำหนดช่วงอายุและเวลาลงทะเบียน |

## ลำดับการทำงานของ `RegisterUser`

1. ตรวจรูปแบบ email
2. ตรวจว่าอายุอยู่ในช่วงที่กำหนด
3. เรียก `GetUserByEmail` เพื่อตรวจ email ซ้ำ
4. สร้าง `model.User`
5. เรียก `CreateUser` และส่ง error จาก repository กลับไปยัง caller

## โจทย์

เริ่มจากรัน test กรณีสำเร็จที่เป็นเฉลยของข้อก่อนหน้า วิเคราะห์ panic ที่พบ แล้วเพิ่มกรณีสำคัญ:

| กรณี | พฤติกรรมที่คาดหวัง |
| --- | --- |
| email ไม่ถูกต้อง | คืน `ErrInvalidEmail` และไม่เรียกสร้าง user |
| อายุต่ำ/สูงเกินกำหนด | คืน validation error และไม่เรียก repository |
| `GetUserByEmail` คืน error | ส่ง error เดิมกลับ |
| พบ user ที่ใช้ email เดียวกัน | คืน `email already exist` |
| ไม่พบ user และ `CreateUser` สำเร็จ | คืน `nil` |
| `CreateUser` คืน error | ส่ง error เดิมกลับ |

Stub อาจเก็บค่าที่ method ได้รับและกำหนดผลลัพธ์แต่ละ method ได้ เพื่อให้ test ตรวจทั้ง output, interaction และข้อมูล `model.User` ที่ service ส่งไปสร้าง

## จุดสังเกตจาก Test ปัจจุบัน

`StubUserRepository.GetUserByEmail` คืน `nil, nil` เพื่อสื่อว่าไม่พบ user แต่ `RegisterUser` อ่าน field `Email` จากผลลัพธ์ทันที ทำให้กรณี success เกิด nil pointer panic

นี่คือสิ่งที่ unit test ช่วยค้นพบ: test double และ production code เข้าใจ contract ไม่ตรงกัน ให้บันทึกสาเหตุและแนวทางแก้ที่ถูกต้องตาม contract ที่ทีมกำหนด ก่อนเปลี่ยน implementation ในขั้นถัดไปของ workshop

## วิธีรัน

```bash
go test -v ./exercise05/...
```

สำหรับ exercise นี้ให้ใช้ test/stub อธิบายปัญหาและเสนอ contract ที่ชัดเจนก่อน เนื่องจากไม่มี exercise ถัดไปให้ดูเฉลย การแก้ production code ให้ทำเมื่อผู้สอนกำหนดขอบเขตเพิ่มเติม
