package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

func main() {
	ctx, c := chromedp.NewContext(context.Background())
	chromedp.ListenTarget(ctx, func(ev interface{}) { if e, ok := ev.(*runtime.EventExceptionThrown); ok { fmt.Println("EXC", e.ExceptionDetails.Exception.Description) } })
	defer c()
	ctx, c2 := context.WithTimeout(ctx, 90*time.Second)
	defer c2()
	out := os.Args[1]
	for _, w := range []int64{1440, 390} {
		for _, h := range []string{"today", "week", "month"} {
			var png []byte
			var txt string
			err := chromedp.Run(ctx, chromedp.EmulateViewport(w, 900),
				chromedp.Navigate("http://localhost:8099/#"+h), chromedp.Sleep(2500*time.Millisecond),
				chromedp.Click(`[data-tm="1"]`, chromedp.ByQuery), chromedp.Evaluate(`document.body.classList.contains("navopen")&&document.querySelector("#menuBtn").click(); document.querySelector("#menuBtn").getAttribute("aria-expanded")==="true"&&document.querySelector("#menuBtn").click()`, nil), chromedp.Sleep(1500*time.Millisecond),
				chromedp.Text(`#cksum`, &txt, chromedp.ByQuery),
				chromedp.FullScreenshot(&png, 80))
			fmt.Println(w, h, txt, err)
			os.WriteFile(fmt.Sprintf("%s/ck-%d-%s.png", out, w, h), png, 0644)
		}
	}
}
