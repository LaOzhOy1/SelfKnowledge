package main

import (
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
)

func writePriceCss(price string) {
	// 1. 创建空白图像
	width, height := 300, 100
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 2. 填充背景色
	bgColor := color.RGBA{240, 240, 240, 255} // 浅灰色背景
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)

	// 3. 设置价格文本和样式
	textColor := color.RGBA{255, 0, 0, 255} // 红色文字
	fontFace := basicfont.Face7x13

	// 4. 计算文本位置居中
	textWidth := len(price) * fontFace.Width
	textHeight := fontFace.Height
	x := (width - textWidth) / 2
	y := (height + textHeight/2) / 2

	// 5. 绘制文本
	drawer := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(textColor),
		Face: fontFace,
		Dot:  fixed.Point26_6{fixed.Int26_6(x * 64), fixed.Int26_6(y * 64)},
	}
	drawer.DrawString(price)

	// 6. 添加CSS样式效果 - 阴影
	addTextShadow(img, price, x, y, 1, 1, color.RGBA{150, 150, 150, 150}, fontFace)

	// 7. 保存为PNG文件
	//file, err := os.Create("price.png")
	//if err != nil {
	//	panic(err)
	//}
	//defer file.Close()
	//
	//err = png.Encode(file, img)
	//if err != nil {
	//	panic(err)
	//}
}

// 添加文字阴影效果
func addTextShadow(img draw.Image, text string, x, y, offsetX, offsetY int, shadowColor color.Color, fontFace font.Face) {
	drawer := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(shadowColor),
		Face: fontFace,
		Dot:  fixed.Point26_6{fixed.Int26_6((x + offsetX) * 64), fixed.Int26_6((y + offsetY) * 64)},
	}
	drawer.DrawString(text)
}
