package main

// INSTRUKSI UNTUK LEETCODE:
// Copy kode di bagian komentar blok di bawah ini dan paste ke LeetCode
// JANGAN copy package main atau import apapun

// =====================================
// KODE UNTUK COPY-PASTE KE LEETCODE:
// =====================================

/*

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
/*
func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    // Membuat dummy head untuk mempermudah konstruksi linked list hasil
    dummyHead := &ListNode{Val: 0}
    current := dummyHead
    carry := 0 // Variabel untuk menyimpan carry (sisa bagi)
    
    // Loop selama masih ada node di l1, l2, atau masih ada carry
    for l1 != nil || l2 != nil || carry != 0 {
        // Ambil nilai dari l1 (jika ada), jika tidak ada maka 0
        val1 := 0
        if l1 != nil {
            val1 = l1.Val
            l1 = l1.Next // Pindah ke node berikutnya
        }
        
        // Ambil nilai dari l2 (jika ada), jika tidak ada maka 0
        val2 := 0
        if l2 != nil {
            val2 = l2.Val
            l2 = l2.Next // Pindah ke node berikutnya
        }
        
        // Hitung total = val1 + val2 + carry dari iterasi sebelumnya
        total := val1 + val2 + carry
        
        // Digit untuk node saat ini adalah total % 10
        digit := total % 10
        
        // Carry untuk iterasi berikutnya adalah total / 10
        carry = total / 10
        
        // Buat node baru dengan digit yang dihitung
        current.Next = &ListNode{Val: digit}
        current = current.Next
    }
    
    // Kembalikan linked list hasil (skip dummy head)
    return dummyHead.Next
}

*/

// KODE UNTUK COPY-PASTE KE LEETCODE:
// =====================================
/*
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
/*
func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    dummyHead := &ListNode{Val: 0}
    current := dummyHead
    carry := 0
    
    for l1 != nil || l2 != nil || carry != 0 {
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
        
        total := val1 + val2 + carry
        digit := total % 10
        carry = total / 10
        
        current.Next = &ListNode{Val: digit}
        current = current.Next
    }
    
    return dummyHead.Next
}
*/