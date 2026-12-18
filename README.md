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
- เขียน mock เองด้วย testify/mock และสร้าง mock ด้วย mockgen/gomock
- ตรวจ argument จำนวนครั้ง และลำดับการเรียก dependency

## ลำดับ Exercise

| Exercise | โจทย์ใหม่ | ดูเฉลยใน |
| --- | --- | --- |
| [01](exercise01/README.md) | เขียน test พื้นฐานของ email และ age validation | Exercise 02 |
| [02](exercise02/README.md) | วิเคราะห์และแก้ error assertion | Exercise 03 |
| [03](exercise03/README.md) | ใช้ dummy เติม dependency และทดสอบ logic ที่อ้างอิงเวลาปัจจุบัน | Exercise 04 |
| [04](exercise04/README.md) | ใช้ repository stub ทดสอบการลงทะเบียนสำเร็จ | Exercise 05 |
| [05](exercise05/README.md) | เพิ่ม test email ซ้ำด้วย stub แยกจาก success | Exercise 06 |
| [06](exercise06/README.md) | เขียน manual mock ด้วย testify/mock และตรวจ interaction | Exercise 07 |
| [07](exercise07/README.md) | สร้าง mock ด้วย `mockgen` และใช้ `gomock` | Completed |
| [Completed](completed/README.md) | เฉลย generated mock และสรุป test doubles ไม่มีโจทย์ใหม่ | บทสุดท้าย |

แนะนำให้ทำตามลำดับ เพราะแต่ละ exercise ต่อยอดจากแนวคิดของข้อก่อนหน้า

## เตรียมเครื่องมือและรัน Test

ติดตั้ง Go เวอร์ชัน 1.26.5 หรือใหม่กว่าตาม `go.mod` แล้วดาวน์โหลด dependencies จาก root ของ repository:

```bash
go mod download
```

รันเฉพาะ exercise ที่กำลังทำ:

```bash
go test -v ./exercise01
go test -v ./exercise02/...
go test -v ./exercise03/...
go test -v ./exercise04/...
go test -v ./exercise05/...
go test -v ./exercise06/...
go test -v ./exercise07/...
go test -v ./completed/...
```

รันทั้งโปรเจกต์:

```bash
go test ./...
```

บาง exercise มี test ที่ยังไม่สมบูรณ์หรือไม่ผ่าน เพราะเป็นโจทย์ของขั้นนั้น จึงควรรันแยกทีละ exercise ระหว่างเรียน

สถานะของ snapshot เริ่มต้น:

- Exercise 01 และ 03 มี test ที่ยังไม่ได้เติม Act/Assert แม้คำสั่งจะผ่านก็ยังไม่ถือว่าทำโจทย์เสร็จ
- Exercise 04 ยังไม่มี success test ของการลงทะเบียน เมื่อเพิ่ม test ด้วย stub ตามโจทย์ test จะพบข้อผิดพลาดในการตรวจ email ซ้ำ ให้บันทึกและวิเคราะห์ผลก่อนดูเฉลยใน Exercise 05
- Exercise 02 มี error assertion ที่ต้องแก้ ส่วน Exercise 05 มี success test ที่ผ่านแล้ว และให้เติม duplicate-email test ด้วย stub แยกก่อนเริ่ม manual mock ใน Exercise 06
- Exercise 06 และ 07 มีเฉลยข้อก่อนหน้าที่รันผ่าน พร้อม TODO test ที่ skip สำหรับโจทย์ใหม่ ให้ทำตาม README แล้วลบ skip เมื่อทำครบ
- Completed เป็นเฉลยสุดท้าย ทุก test ต้องผ่านและไม่มี TODO skip

## เครื่องมือสำหรับบท Mock

ใช้ `testify/mock` เวอร์ชันเดียวกับ `testify` ในโปรเจกต์ และ `go.uber.org/mock` เวอร์ชัน `v0.6.0` สำหรับ `gomock`/`mockgen` โดย pin เวอร์ชัน generator ไว้ใน directive แล้ว ติดตั้ง dependencies ตาม `go.mod` ด้วย `go mod download` การรัน test ใน Completed ใช้ generated mock ที่ให้มาได้ทันที ส่วนการสร้างใหม่ให้รัน:

```bash
go generate ./completed/repository
```

สำหรับโจทย์ข้อ 07 ให้เปลี่ยน path เป็น `./exercise07/repository` รายละเอียดอยู่ใน README ของแต่ละข้อ เครื่องมืออ้างอิงจาก [GoMock](https://github.com/uber-go/mock) และ [testify/mock](https://pkg.go.dev/github.com/stretchr/testify/mock)

## หมายเหตุเรื่องแต่ละ Snapshot

แต่ละ exercise ใช้ import path ของตัวเองและอาจมีทั้ง test และ production code ที่เปลี่ยนจากข้อก่อนหน้า เพื่อแสดงแนวทางปรับ design ให้ทดสอบง่ายขึ้น ควรทำงานภายในโฟลเดอร์ของ exercise ปัจจุบันและทำตามขอบเขตที่ README ของข้อนั้นระบุ
