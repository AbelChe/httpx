package main

import (
	"fmt"
	"log"

	"github.com/projectdiscovery/goflags"
	"github.com/projectdiscovery/gologger"
	"github.com/projectdiscovery/gologger/levels"
	"github.com/projectdiscovery/httpx/runner"
)

func main() {
	gologger.DefaultLogger.SetMaxLevel(levels.LevelVerbose) // increase the verbosity (optional)

	options := runner.Options{
		InputTargetHost: goflags.StringSlice{
			//"nursing.lzihospital.cn,103.213.96.250:443",
			//"https://nursing.lzihospital.cn:443",
			"https://nursing.lzihospital.cn:443\t103.213.96.250",
		},
		Resolvers: []string{
			"223.5.5.5:53", "223.6.6.6:53", "119.29.29.29:53", "180.76.76.76:53",
			"1.2.4.8:53", "210.2.4.8:53", "1.1.1.1:53",
			"1.0.0.1:53", "8.8.8.8:53", "8.8.4.4:53",
		},
		//TlsImpersonate:            true,
		//TLSGrab:                   true, // 获取证书信息
		NoFallbackScheme:          true,
		FollowRedirects:           true, // TODO: 保存first response 和 final response
		Methods:                   "GET",
		DisableUpdateCheck:        true,
		ProbeAllIPS:               false,
		NoFallback:                false,
		Threads:                   50,
		Verbose:                   false,
		ExtractTitle:              true,
		StatusCode:                true,
		FollowHostRedirects:       false,
		RandomAgent:               true,
		Location:                  false,
		Timeout:                   15,
		Delay:                     -1,
		MaxRedirects:              3,
		OutputIP:                  true,
		OutputCName:               true,
		ShowStatistics:            false,
		MaxResponseBodySizeToSave: 2147483647,
		MaxResponseBodySizeToRead: 2147483647,
		RateLimit:                 150,
		Probe:                     false, // MUST be false! If not, may be detected to the different protocol with port service scan by serverscan.
		HostMaxErrors:             30,
		Screenshot:                false,
		ScreenshotTimeout:         10000000000,
		ScreenshotIdle:            1000000000,
		UseInstalledChrome:        true, // 需要在环境变量中指定chrome目录
		Favicon:                   true,
		OutputFilterErrorPagePath: "filtered_error_page.json",
		OnResult: func(r runner.Result) {
			// handle error
			if r.Err != nil {
				fmt.Printf("[Err] %s: %s\n", r.Input, r.Err)
				return
			}
			fmt.Printf("################# %s Host: %s    %s %d\n", r.Input, r.Host, r.Title, r.StatusCode)
		},
		Debug:        true,
		DisableStdin: true,
	}

	if err := options.ValidateOptions(); err != nil {
		log.Fatal(err)
	}

	httpxRunner, err := runner.New(&options)
	if err != nil {
		log.Fatal(err)
	}
	defer httpxRunner.Close()

	httpxRunner.RunEnumeration()
}
