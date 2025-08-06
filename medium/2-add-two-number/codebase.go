package main

import "fmt"

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
type ListNode struct {
    Val  int
    Next *ListNode
}

// addTwoNumbers menambahkan dua angka yang direpresentasikan sebagai linked list
// Kompleksitas waktu: O(max(m,n)) dimana m dan n adalah panjang l1 dan l2
// Kompleksitas ruang: O(max(m,n)) untuk menyimpan hasil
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

// Fungsi helper untuk membuat linked list dari slice
func createLinkedList(nums []int) *ListNode {
    if len(nums) == 0 {
        return nil
    }
    
    head := &ListNode{Val: nums[0]}
    current := head
    
    for i := 1; i < len(nums); i++ {
        current.Next = &ListNode{Val: nums[i]}
        current = current.Next
    }
    
    return head
}

// Fungsi helper untuk mencetak linked list
func printLinkedList(head *ListNode) {
    fmt.Print("[")
    for head != nil {
        fmt.Print(head.Val)
        if head.Next != nil {
            fmt.Print(",")
        }
        head = head.Next
    }
    fmt.Println("]")
}

// Fungsi helper untuk mengkonversi linked list ke slice (untuk testing)
func linkedListToSlice(head *ListNode) []int {
    var result []int
    for head != nil {
        result = append(result, head.Val)
        head = head.Next
    }
    return result
}

func main() {
    // Contoh 1: [2,4,3] + [5,6,4] = [7,0,8]
    // Representasi: 342 + 465 = 807
    fmt.Println("=== Contoh 1 ===")
    l1 := createLinkedList([]int{2, 4, 3})
    l2 := createLinkedList([]int{5, 6, 4})
    
    fmt.Print("Input l1: ")
    printLinkedList(l1)
    fmt.Print("Input l2: ")
    printLinkedList(l2)
    
    result1 := addTwoNumbers(l1, l2)
    fmt.Print("Output: ")
    printLinkedList(result1)
    fmt.Println("Penjelasan: 342 + 465 = 807")
    fmt.Println()
    
    // Contoh 2: [0] + [0] = [0]
    fmt.Println("=== Contoh 2 ===")
    l3 := createLinkedList([]int{0})
    l4 := createLinkedList([]int{0})
    
    fmt.Print("Input l1: ")
    printLinkedList(l3)
    fmt.Print("Input l2: ")
    printLinkedList(l4)
    
    result2 := addTwoNumbers(l3, l4)
    fmt.Print("Output: ")
    printLinkedList(result2)
    fmt.Println("Penjelasan: 0 + 0 = 0")
    fmt.Println()
    
    // Contoh 3: [9,9,9,9,9,9,9] + [9,9,9,9] = [8,9,9,9,0,0,0,1]
    fmt.Println("=== Contoh 3 ===")
    l5 := createLinkedList([]int{9, 9, 9, 9, 9, 9, 9})
    l6 := createLinkedList([]int{9, 9, 9, 9})
    
    fmt.Print("Input l1: ")
    printLinkedList(l5)
    fmt.Print("Input l2: ")
    printLinkedList(l6)
    
    result3 := addTwoNumbers(l5, l6)
    fmt.Print("Output: ")
    printLinkedList(result3)
    fmt.Println("Penjelasan: 9999999 + 9999 = 10009998")
}