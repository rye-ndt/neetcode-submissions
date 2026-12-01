const size = 1009 

type MyHashSet struct {
	buckets [size][]int
}

func Constructor() MyHashSet {
	return MyHashSet{}
}

func (this *MyHashSet) hash(key int) int {
	return key % size 
}

func (this *MyHashSet) Add(key int) {
	if this.Contains(key) { return }

	h := this.hash(key)
	this.buckets[h] = append(this.buckets[h], key)
}

func (this *MyHashSet) Remove(key int) {
	if !this.Contains(key) { return }

	left := []int{}
	h := this.hash(key)

	for _, k := range this.buckets[h] {
		if k != key { left = append(left, k) }
	}

	this.buckets[h] = left
}

func (this *MyHashSet) Contains(key int) bool {
	for _, k := range this.buckets[this.hash(key)] {
		if k == key { return true }
	}

	return false
}