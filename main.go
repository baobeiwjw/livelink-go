package main

import (
	"fmt"

	"github.com/tglivelink/livelink-go/pkg/client"
	"github.com/tglivelink/livelink-go/sign"
)

var secret = client.Secret{}

func Init() {
	secret = client.Secret{
		// 换成平台自己的sigkey+seckey
		SigKey: "用户sigkey记得替换",
		SecKey: "用户seckey记得替换",
	}
	client.DefaultClient = client.New(secret)
}

func main() {
	Init()
	// // 场景1: 账号绑定的code、sig,生成拉起小程序参数
	// param := sign.MiniProgramReq{
	//	Param: client.Param{
	//		GameId:     "yxzj",
	//		LivePlatId: "test",
	//		User: &client.PlatUser{
	//			Userid: "emmmmm",
	//		},
	//		ActId:     10883,
	//		TimeStamp: 1739776318,
	//		//Ext: map[string]string{
	//		//	"gameAuthScene": "act_7286", // 隐私授权用
	//		//},
	//	},
	//	FaceUrl:  "https://game.gtimg.cn/images/mp/livelink-logo.png",
	//	NickName: "LiveLink",
	// }
	// arg, _ := sign.SignForMiniProgram(&param, &secret)
	// fmt.Printf("正绑小程序拉起arg:%s\n", arg.Encode())

	// 场景2:流程调用：
	param := client.Param{
		ActId:      10883,
		GameId:     "yxzj",
		LivePlatId: "test",
		User: &client.PlatUser{
			Userid: "emmmmm",
		},
		// Ext:     map[string]string{},
		Version:   "2.0",
		TimeStamp: 1739776910,
		Nonce:     "XmIwZX",
	}
	arg, _ := sign.Sign(&param, &secret)
	fmt.Printf("流程调用arg:%s\n", arg.Encode())

	// // 场景3: 反绑
	// reverseParam := client.ReverseParam{
	// 	GameUserInfo: client.GameUserInfoReverse{
	// 		GameOpenId: "owanlss4B5660HAwnPyb89VNsyzQ",
	// 		AccType:    "wx",
	// 		Area:       "4",
	// 		RoleId:     "owanlss4B5660HAwnPyb89VNsyzQ",
	// 		PlatId:     "0",
	// 		Partition:  "4149",
	// 	},
	// 	TimeStamp: 1742297329,
	// 	Nonce:     "65Z4i7gB",
	// }
	//
	// arg, _ := sign.ReverseSign(&reverseParam, &secret)
	// fmt.Printf("反绑用arg:%s\n", arg.Encode())

}
