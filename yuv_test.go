package main

import "testing"

func TestI420(t *testing.T) {
	// ค่ามาตรฐาน BT.709 ช่วง TV
	for _, c := range []struct{ rgb, yuv [3]int }{
		{[3]int{255, 255, 255}, [3]int{235, 128, 128}}, {[3]int{0, 0, 0}, [3]int{16, 128, 128}},
		{[3]int{255, 0, 0}, [3]int{63, 102, 240}}, {[3]int{0, 255, 0}, [3]int{173, 42, 26}}, {[3]int{0, 0, 255}, [3]int{32, 240, 118}},
	} {
		w, h := 34, 18
		src, dst := make([]byte, w*h*4), make([]byte, w*h*3/2)
		for i := 0; i < len(src); i += 4 {
			src[i], src[i+1], src[i+2], src[i+3] = byte(c.rgb[0]), byte(c.rgb[1]), byte(c.rgb[2]), 255
		}
		toI420(dst, src, w, h)
		for i, v := range dst {
			want := c.yuv[0]
			if i >= w*h*5/4 {
				want = c.yuv[2]
			} else if i >= w*h {
				want = c.yuv[1]
			}
			if d := int(v) - want; d < -1 || d > 1 {
				t.Fatalf("%v: ตำแหน่ง %d ได้ %d ต้องเป็น %d", c.rgb, i, v, want)
			}
		}
	}
}

func BenchmarkI420(b *testing.B) {
	src, dst := make([]byte, 1920*1080*4), make([]byte, 1920*1080*3/2)
	for b.Loop() {
		toI420(dst, src, 1920, 1080)
	}
}
