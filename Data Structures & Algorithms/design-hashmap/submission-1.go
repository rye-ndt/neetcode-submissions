const size = 1009 
const plus = 2 

type MyHashMap struct {
	buckets [size][size + plus]int
}

func Constructor() MyHashMap {
    return MyHashMap{}
}

func (this *MyHashMap) hash(key int, extra bool) int {
	if extra { return key % (size + plus) }
	return key % size
}

func (this *MyHashMap) Put(key int, value int) {
	if value == 0 { value = -1 }
	this.buckets[this.hash(key, false)][this.hash(key, true)] = value
}	

func (this *MyHashMap) Get(key int) int {
	v := this.buckets[this.hash(key, false)][this.hash(key, true)] 

	if v == 0 { return -1 }
	if v == -1 { return 0 }
	return v
}

func (this *MyHashMap) Remove(key int) {
    this.buckets[this.hash(key, false)][this.hash(key, true)] = 0
}

/**
 * Your MyHashMap object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Put(key,value);
 * param_2 := obj.Get(key);
 * obj.Remove(key);
 */