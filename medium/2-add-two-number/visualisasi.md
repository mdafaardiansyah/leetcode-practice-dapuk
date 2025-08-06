# Visualisasi: Add Two Numbers - LeetCode Problem 2

## 📋 Penjelasan Masalah

Kita diberikan dua linked list yang merepresentasikan angka dalam urutan terbalik (reverse order). Setiap node berisi satu digit (0-9). Tugas kita adalah menjumlahkan kedua angka tersebut dan mengembalikan hasilnya sebagai linked list.

## 🎯 Contoh Visualisasi

### Contoh 1: 342 + 465 = 807

```
Input:
l1: [2] -> [4] -> [3] -> null  (merepresentasikan 342)
l2: [5] -> [6] -> [4] -> null  (merepresentasikan 465)

Proses Penjumlahan:
Step 1: 2 + 5 = 7, carry = 0
Step 2: 4 + 6 = 10, digit = 0, carry = 1
Step 3: 3 + 4 + 1(carry) = 8, carry = 0

Output:
result: [7] -> [0] -> [8] -> null  (merepresentasikan 807)
```

### Visualisasi Step-by-Step:

```
Iterasi 1:
┌─────┐    ┌─────┐    ┌─────┐
│  2  │ -> │  4  │ -> │  3  │ -> null
└─────┘    └─────┘    └─────┘
   ↑
  l1

┌─────┐    ┌─────┐    ┌─────┐
│  5  │ -> │  6  │ -> │  4  │ -> null
└─────┘    └─────┘    └─────┘
   ↑
  l2

Penjumlahan: 2 + 5 + 0(carry) = 7
Digit: 7, Carry: 0

Result: [7] -> ...

---

Iterasi 2:
┌─────┐    ┌─────┐    ┌─────┐
│  2  │ -> │  4  │ -> │  3  │ -> null
└─────┘    └─────┘    └─────┘
              ↑
             l1

┌─────┐    ┌─────┐    ┌─────┐
│  5  │ -> │  6  │ -> │  4  │ -> null
└─────┘    └─────┘    └─────┘
              ↑
             l2

Penjumlahan: 4 + 6 + 0(carry) = 10
Digit: 0, Carry: 1

Result: [7] -> [0] -> ...

---

Iterasi 3:
┌─────┐    ┌─────┐    ┌─────┐
│  2  │ -> │  4  │ -> │  3  │ -> null
└─────┘    └─────┘    └─────┘
                         ↑
                        l1

┌─────┐    ┌─────┐    ┌─────┐
│  5  │ -> │  6  │ -> │  4  │ -> null
└─────┘    └─────┘    └─────┘
                         ↑
                        l2

Penjumlahan: 3 + 4 + 1(carry) = 8
Digit: 8, Carry: 0

Result: [7] -> [0] -> [8] -> null
```

## 🔍 Algoritma Langkah demi Langkah

### 1. Inisialisasi
```go
dummyHead := &ListNode{Val: 0}  // Node dummy untuk mempermudah
current := dummyHead            // Pointer untuk membangun result
carry := 0                      // Menyimpan carry dari penjumlahan
```

### 2. Loop Utama
```go
for l1 != nil || l2 != nil || carry != 0 {
    // Ambil nilai dari l1 dan l2 (atau 0 jika null)
    val1 := 0
    if l1 != nil {
        val1 = l1.Val
        l1 = l1.Next
    }
    
    val2 := 0
    if l2 != nil {
        val2 = l2.Val
        l2 = l2.Next
    }
    
    // Hitung total dan digit
    total := val1 + val2 + carry
    digit := total % 10
    carry = total / 10
    
    // Buat node baru
    current.Next = &ListNode{Val: digit}
    current = current.Next
}
```

### 3. Return Result
```go
return dummyHead.Next  // Skip dummy head
```

## 📊 Kompleksitas

- **Kompleksitas Waktu**: O(max(m, n))
  - m = panjang linked list l1
  - n = panjang linked list l2
  - Kita harus mengiterasi semua node dari kedua linked list

- **Kompleksitas Ruang**: O(max(m, n))
  - Untuk menyimpan hasil dalam linked list baru
  - Dalam worst case, hasil bisa memiliki max(m, n) + 1 node

## 🎨 Contoh Kasus Edge

### Kasus dengan Carry di Akhir
```
Input:
l1: [9] -> [9] -> null  (99)
l2: [1] -> null        (1)

Proses:
Step 1: 9 + 1 = 10, digit = 0, carry = 1
Step 2: 9 + 0 + 1(carry) = 10, digit = 0, carry = 1
Step 3: 0 + 0 + 1(carry) = 1, digit = 1, carry = 0

Output:
result: [0] -> [0] -> [1] -> null  (100)
```

### Kasus Panjang Berbeda
```
Input:
l1: [9] -> [9] -> [9] -> [9] -> null  (9999)
l2: [1] -> null                      (1)

Proses:
Step 1: 9 + 1 = 10, digit = 0, carry = 1
Step 2: 9 + 0 + 1(carry) = 10, digit = 0, carry = 1
Step 3: 9 + 0 + 1(carry) = 10, digit = 0, carry = 1
Step 4: 9 + 0 + 1(carry) = 10, digit = 0, carry = 1
Step 5: 0 + 0 + 1(carry) = 1, digit = 1, carry = 0

Output:
result: [0] -> [0] -> [0] -> [0] -> [1] -> null  (10000)
```

## 💡 Tips dan Best Practices

1. **Gunakan Dummy Head**: Mempermudah konstruksi linked list hasil
2. **Handle Null Pointers**: Selalu cek apakah node masih ada sebelum mengakses nilai
3. **Jangan Lupa Carry**: Carry bisa ada bahkan setelah kedua linked list habis
4. **Optimasi Memory**: Bisa memodifikasi salah satu input list untuk menghemat memory (tapi tidak recommended untuk interview)

## 🔧 Variasi Masalah

1. **Add Two Numbers II**: Angka disimpan dalam urutan normal (bukan terbalik)
2. **Multiply Two Numbers**: Mengalikan dua angka dalam linked list
3. **Subtract Two Numbers**: Mengurangi dua angka dalam linked list

## 🎯 Key Takeaways

- Masalah ini mengajarkan manipulasi linked list dan aritmatika dasar
- Penting untuk memahami konsep carry dalam penjumlahan
- Dummy head adalah teknik yang sangat berguna untuk linked list
- Selalu pertimbangkan edge cases seperti carry di akhir dan panjang yang berbeda