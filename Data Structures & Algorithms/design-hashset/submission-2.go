type MyHashSet struct {
	Vals []int
}

func Constructor() MyHashSet {
    return MyHashSet{
		Vals: []int{},
	}
}

func (this *MyHashSet) Add(key int) {
    newVals := make([]int, max(key, len(this.Vals)) + 2)
	copy(newVals, this.Vals)
	newVals[key] = 1
	this.Vals = newVals
}

func (this *MyHashSet) Remove(key int) {
	if key < len(this.Vals) {
    	this.Vals[key] = 0
	}
}

func (this *MyHashSet) Contains(key int) bool {
    return key < len(this.Vals) && this.Vals[key] == 1
}

/**
 * Your MyHashSet object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Add(key);
 * obj.Remove(key);
 * param_3 := obj.Contains(key);
 */
 