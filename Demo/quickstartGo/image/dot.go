package main

import (
	"image"
	"image/color"
)

// 定义数字的模板，每个数字由7x7的点阵表示
var digitTemplates = map[rune][7][7]bool{
	'0': {
		{true, true, true, true, true, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, true, true, true, true, true},
	},
	'1': {
		{false, false, false, true, true, false, false},
		{false, false, true, true, true, false, false},
		{false, false, false, true, true, false, false},
		{false, false, false, true, true, false, false},
		{false, false, false, true, true, false, false},
		{false, false, false, true, true, false, false},
		{false, false, true, true, true, true, false},
	},
	'2': {
		{true, true, true, true, true, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, true, true, false},
		{false, false, false, true, true, false, false},
		{false, false, true, true, false, false, false},
		{false, true, true, false, false, false, false},
		{true, true, true, true, true, true, true},
	},
	'3': {
		{true, true, true, true, true, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, false, true, true},
		{false, false, true, true, true, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, false, true, true},
		{true, true, true, true, true, true, true},
	},
	'4': {
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, true, true, true, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, false, true, true},
	},
	'5': {
		{true, true, true, true, true, true, true},
		{true, true, false, false, false, false, false},
		{true, true, false, false, false, false, false},
		{true, true, true, true, true, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, false, true, true},
		{true, true, true, true, true, true, true},
	},
	'6': {
		{true, true, true, true, true, true, true},
		{true, true, false, false, false, false, false},
		{true, true, false, false, false, false, false},
		{true, true, true, true, true, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, true, true, true, true, true},
	},
	'7': {
		{true, true, true, true, true, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, true, true, false},
		{false, false, false, true, true, false, false},
		{false, false, true, true, false, false, false},
		{false, false, true, true, false, false, false},
		{false, false, true, true, false, false, false},
	},
	'8': {
		{true, true, true, true, true, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, true, true, true, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, true, true, true, true, true},
	},
	'9': {
		{true, true, true, true, true, true, true},
		{true, true, false, false, false, true, true},
		{true, true, false, false, false, true, true},
		{true, true, true, true, true, true, true},
		{false, false, false, false, false, true, true},
		{false, false, false, false, false, true, true},
		{true, true, true, true, true, true, true},
	},
	'.': {
		{false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false},
		{false, false, false, true, true, false, false},
	},
	'$': {
		{false, false, true, true, true, true, false},
		{false, true, true, false, false, true, true},
		{false, true, true, false, false, false, false},
		{false, false, true, true, true, false, false},
		{false, false, false, false, true, true, false},
		{false, true, true, false, false, true, true},
		{false, false, true, true, true, true, false},
	},
}

func writePrice(price string) {
	// 创建画布
	imgWidth, imgHeight := 300, 100
	img := image.NewRGBA(image.Rect(0, 0, imgWidth, imgHeight))

	// 填充背景色
	bgColor := color.RGBA{240, 240, 240, 255}
	for y := 0; y < imgHeight; y++ {
		for x := 0; x < imgWidth; x++ {
			img.Set(x, y, bgColor)
		}
	}

	// 计算开始绘制的位置（居中）
	pixelSize := 5 // 每个像素点的大小
	padding := 3   // 数字间的间距
	numHeight := 7 * pixelSize
	xStart := (imgWidth - (len(price)*7*pixelSize + (len(price)-1)*padding)) / 2
	yStart := (imgHeight - numHeight) / 2

	// 绘制每个字符
	for _, char := range price {
		template, ok := digitTemplates[char]
		if !ok {
			continue
		}

		for row := 0; row < 7; row++ {
			for col := 0; col < 7; col++ {
				if template[row][col] {
					// 绘制一个小方块代表一个像素点
					xPos := xStart + col*pixelSize
					yPos := yStart + row*pixelSize

					// 主颜色
					mainColor := color.RGBA{255, 0, 0, 255} // 红色
					for dy := 0; dy < pixelSize; dy++ {
						for dx := 0; dx < pixelSize; dx++ {
							img.Set(xPos+dx, yPos+dy, mainColor)
						}
					}

					// 添加阴影效果
					shadowColor := color.RGBA{150, 0, 0, 150}
					for dy := 0; dy < pixelSize; dy++ {
						for dx := 0; dx < pixelSize; dx++ {
							img.Set(xPos+dx+1, yPos+dy+1, shadowColor)
						}
					}
				}
			}
		}

		xStart += 7*pixelSize + padding
	}

	//// 保存图像
	//file, err := os.Create("digital_price.png")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//defer file.Close()
	//
	//if err := png.Encode(file, img); err != nil {
	//	log.Fatal(err)
	//}
	//
	//println("图像已保存为 digital_price.png")
}
