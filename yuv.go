package main

import (
	"runtime"
	"sync"
)

// toI420 แปลง RGBA เป็น YUV 4:2:0 (BT.709 ช่วง TV) แบ่งงานตามแกนซีพียู
// แปลงครั้งเดียวแล้วใช้ซ้ำได้ ภาพนิ่งจึงไม่ต้องแปลงใหม่ทุกเฟรม
func toI420(dst, src []byte, w, h int) {
	n := min(runtime.NumCPU(), 8)
	y, u, v := dst[:w*h], dst[w*h:w*h*5/4], dst[w*h*5/4:]
	var wg sync.WaitGroup
	for i := range n {
		a, b := h/2*i/n*2, h/2*(i+1)/n*2
		wg.Go(func() {
			for r := a; r < b; r += 2 {
				s0, s1 := src[r*w*4:(r+1)*w*4], src[(r+1)*w*4:(r+2)*w*4]
				y0, y1 := y[r*w:(r+1)*w], y[(r+1)*w:(r+2)*w]
				uu, vv := u[r/2*w/2:(r/2+1)*w/2], v[r/2*w/2:(r/2+1)*w/2]
				for x := 0; x+1 < w; x += 2 {
					p, q := s0[x*4:x*4+8:x*4+8], s1[x*4:x*4+8:x*4+8]
					r0, g0, b0 := int32(p[0]), int32(p[1]), int32(p[2])
					r1, g1, b1 := int32(p[4]), int32(p[5]), int32(p[6])
					r2, g2, b2 := int32(q[0]), int32(q[1]), int32(q[2])
					r3, g3, b3 := int32(q[4]), int32(q[5]), int32(q[6])
					y0[x] = byte((11966*r0 + 40254*g0 + 4064*b0 + 1081344) >> 16)
					y0[x+1] = byte((11966*r1 + 40254*g1 + 4064*b1 + 1081344) >> 16)
					y1[x] = byte((11966*r2 + 40254*g2 + 4064*b2 + 1081344) >> 16)
					y1[x+1] = byte((11966*r3 + 40254*g3 + 4064*b3 + 1081344) >> 16)
					R, G, B := r0+r1+r2+r3, g0+g1+g2+g3, b0+b1+b2+b3
					uu[x/2] = byte((-6596*R - 22189*G + 28784*B + 33685504) >> 18)
					vv[x/2] = byte((28784*R - 26145*G - 2639*B + 33685504) >> 18)
				}
			}
		})
	}
	wg.Wait()
}
