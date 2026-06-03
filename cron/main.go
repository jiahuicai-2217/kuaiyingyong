package main

import (
	"log"
)

func main() {
	defer func() {
		if err := recover(); err != nil {
			log.Println("mh_playlet_server/cron crashed, error:", err)
		}
	}()

	log.Println("starting...")

	// // 创建一个新的 Chrome 实例
	// ctx, cancel := chromedp.NewContext(context.Background())
	// defer cancel()

	// // 定义一个变量来存储请求链接
	// var requestURL string

	// // 监听网络请求
	// chromedp.ListenTarget(ctx, func(ev interface{}) {
	// 	// 检查事件类型
	// 	switch ev := ev.(type) {
	// 	case *network.EventRequestWillBeSent:
	// 		// RequestWillBeSent:
	// 		// 当请求被发送时，记录请求的 URL
	// 		// 这里只记录了第一个请求，您可以根据需要进行过滤
	// 		requestURL = ev.Request.URL
	// 	}
	// })

	// // 执行任务：打开网页，点击按钮，然后提取请求 URL
	// log.Println("点击后的请求链接:111")
	// var result string
	// err := chromedp.Run(ctx,
	// 	// 导航到目标页面
	// 	chromedp.Navigate("https://passport.jd.com/common/loginPage?from=media&btnTag=&ReturnUrl=https://rmpx.jd.com/"),

	// 	// 填写用户名和密码
	// 	chromedp.SendKeys(`#loginname`, "maplehaze", chromedp.ByID),
	// 	chromedp.SendKeys(`#nloginpwd`, "123456", chromedp.ByID),

	// 	// 模拟点击登录按钮
	// 	chromedp.Click(`#paipaiLoginSubmit`, chromedp.ByID),

	// 	// 模拟点击一个按钮（假设按钮的 ID 是 #loginButton）
	// 	// chromedp.Click("#paipaiLoginSubmit"),

	// 	// 等待页面加载并提取一些内容
	// 	// chromedp.Text("#welcomeMessage", &result, chromedp.ByID),
	// )
	// log.Println("点击后的请求链接:")
	// if err != nil {
	// 	log.Fatalf("执行操作失败: %v", err)
	// }

	// // 打印提取到的结果
	// log.Println("提取的内容:", result)

	// // 打印请求的 URL
	// log.Println("点击后的请求链接:", requestURL)

	log.Println("waiting...")
	select {}

}
