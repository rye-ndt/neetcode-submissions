type NumMatrix struct {
	vals [][]int
}

func Constructor(matrix [][]int) NumMatrix {
	return NumMatrix{
		vals: matrix,
	}
}

func (this *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	// x=2; y=1 
	// x=4; y=2
	total := 0

	for y := row1; y <= row2; y++ {
		for x := col1; x <= col2; x++ {
			total += this.vals[y][x]
		}
	}

	return total
}

// Your NumMatrix object will be instantiated and called as such:
// obj := Constructor(matrix)
// param_1 := obj.SumRegion(row1,col1,row2,col2)
