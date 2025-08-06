# LeetCode Problem 2: Add Two Numbers

## 📝 Deskripsi

Solusi untuk masalah LeetCode "Add Two Numbers" (Medium) yang mengimplementasikan penjumlahan dua angka yang direpresentasikan sebagai linked list dalam urutan terbalik.

## 📁 Struktur File

```
2-add-two-number/
├── codebase.go          # Implementasi solusi lengkap dengan test cases
├── instruction.mdc      # Deskripsi masalah dari LeetCode
├── visualisasi.md       # Penjelasan visual dan step-by-step
└── README.md           # Dokumentasi proyek ini
```

## 🚀 Cara Menjalankan

### Prasyarat
- Go 1.16 atau versi lebih baru

### Menjalankan Kode
```bash
# Masuk ke direktori
cd /home/dafa/course/DSA/leetcode/medium/2-add-two-number

# Jalankan program
go run codebase.go
```

### Output yang Diharapkan
```
=== Contoh 1 ===
Input l1: [2,4,3]
Input l2: [5,6,4]
Output: [7,0,8]
Penjelasan: 342 + 465 = 807

=== Contoh 2 ===
Input l1: [0]
Input l2: [0]
Output: [0]
Penjelasan: 0 + 0 = 0

=== Contoh 3 ===
Input l1: [9,9,9,9,9,9,9]
Input l2: [9,9,9,9]
Output: [8,9,9,9,0,0,0,1]
Penjelasan: 9999999 + 9999 = 10009998
```

## 🧠 Penjelasan Algoritma

### Konsep Utama
1. **Linked List Terbalik**: Digit paling kanan (satuan) ada di head
2. **Carry Handling**: Menangani sisa bagi dari penjumlahan
3. **Dummy Head**: Teknik untuk mempermudah konstruksi linked list

### Langkah-langkah
1. Inisialisasi dummy head dan pointer current
2. Loop selama masih ada node di l1, l2, atau carry > 0
3. Ambil nilai dari kedua node (atau 0 jika null)
4. Hitung total = val1 + val2 + carry
5. Buat node baru dengan digit = total % 10
6. Update carry = total / 10
7. Pindah ke node berikutnya
8. Return hasil (skip dummy head)

### Kompleksitas
- **Waktu**: O(max(m, n)) - m dan n adalah panjang kedua linked list
- **Ruang**: O(max(m, n)) - untuk menyimpan hasil

## 🎯 Test Cases

Kode ini mencakup semua test cases dari LeetCode:

1. **Normal Case**: [2,4,3] + [5,6,4] = [7,0,8]
2. **Zero Case**: [0] + [0] = [0]
3. **Carry Case**: [9,9,9,9,9,9,9] + [9,9,9,9] = [8,9,9,9,0,0,0,1]

## 📚 Pembelajaran

### Konsep yang Dipelajari
- Manipulasi linked list
- Aritmatika dengan carry
- Pointer manipulation di Go
- Edge case handling

### Best Practices
- Menggunakan dummy head untuk linked list construction
- Proper null pointer checking
- Clear variable naming
- Comprehensive commenting

## 🔗 Referensi

- [LeetCode Problem 2](https://leetcode.com/problems/add-two-numbers/)
- [Go Documentation](https://golang.org/doc/)
- [Linked List Data Structure](https://en.wikipedia.org/wiki/Linked_list)

## 📖 File Terkait

- `visualisasi.md`: Penjelasan visual lengkap dengan diagram
- `instruction.mdc`: Deskripsi masalah original dari LeetCode
- `codebase.go`: Implementasi solusi dengan test cases