# Go Unit Test Exercise 101

โปรเจกต์นี้เป็น workshop สำหรับฝึกเขียน unit test ใน Go แบบค่อยเป็นค่อยไป ตั้งแต่ test function ขนาดเล็ก ไปจนถึงการจัดการ dependency ของ service ด้วย test double

## รูปแบบของ Workshop

แต่ละโฟลเดอร์เป็น snapshot ของบทเรียน โดย **exercise ถัดไปจะมีเฉลยของ exercise ก่อนหน้า** และมีโจทย์ใหม่ให้ทำต่อ:

1. อ่าน README และทำโจทย์ใน exercise ปัจจุบัน
2. รัน test ของ exercise นั้นจนเข้าใจผลลัพธ์
3. เมื่อทำเสร็จแล้วจึงเปิด exercise ถัดไปเพื่อเปรียบเทียบกับเฉลย
4. ทำโจทย์ใหม่ที่ต่อท้ายอยู่ใน exercise ถัดไป

หากต้องการลองทำด้วยตัวเอง ไม่ควรเปิดไฟล์ test หรือ production code ของ exercise ถัดไปก่อน เพราะอาจเห็นแนวทางเฉลย

## สิ่งที่จะได้ฝึก

- แบ่ง test เป็น Arrange, Act และ Assert
- ใช้ subtest และ table-driven test
- เลือก assertion ให้เหมาะกับค่าปกติและ error
- ทดสอบ unexported function จาก internal และ external test package
- จัดกลุ่ม test และใช้ setup ร่วมกันด้วย `testify/suite`
- ทำให้ logic ที่ขึ้นกับเวลาทดสอบซ้ำได้ผลเดิม
- ใช้ dummy และ stub แทน dependency จริง
- ใช้ test ช่วยค้นหาความผิดปกติของ production code

## ลำดับ Exercise

| Exercise | โจทย์ใหม่ | ดูเฉลยใน |
| --- | --- | --- |
| [01](exercise01/README.md) | เขียน test พื้นฐานของ email และ age validation | Exercise 02 |
| [02](exercise02/README.md) | วิเคราะห์และแก้ error assertion | Exercise 03 |
| [03](exercise03/README.md) | ทดสอบ logic ที่อ้างอิงเวลาปัจจุบัน | Exercise 04 |
| [04](exercise04/README.md) | ใช้ repository stub ทดสอบการลงทะเบียนสำเร็จ | Exercise 05 |
| [05](exercise05/README.md) | ใช้ test วิเคราะห์ nil panic และเพิ่ม service test cases | ไม่มีเฉลยใน repository นี้ |

แนะนำให้ทำตามลำดับ เพราะแต่ละ exercise ต่อยอดจากแนวคิดของข้อก่อนหน้า

## วิธีรัน Test

รันเฉพาะ exercise ที่กำลังทำ:

```bash
go test -v ./exercise01
go test -v ./exercise02/...
go test -v ./exercise03/...
go test -v ./exercise04/...
go test -v ./exercise05/...
```

รันทั้งโปรเจกต์:

```bash
go test ./...
```

บาง exercise มี test ที่ยังไม่สมบูรณ์หรือไม่ผ่าน เพราะเป็นโจทย์ของขั้นนั้น จึงควรรันแยกทีละ exercise ระหว่างเรียน

## หมายเหตุเรื่องแต่ละ Snapshot

แต่ละ exercise ใช้ import path ของตัวเองและอาจมีทั้ง test และ production code ที่เปลี่ยนจากข้อก่อนหน้า เพื่อแสดงแนวทางปรับ design ให้ทดสอบง่ายขึ้น ควรทำงานภายในโฟลเดอร์ของ exercise ปัจจุบันและทำตามขอบเขตที่ README ของข้อนั้นระบุ
