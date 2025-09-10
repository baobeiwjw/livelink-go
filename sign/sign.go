package sign

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cast"
	"github.com/tglivelink/livelink-go/pkg/client"
	"github.com/tglivelink/livelink-go/pkg/codec"
	"net/url"
)

/**************************/

type MiniProgramReq struct {
	client.Param
	FaceUrl  string `json:"faceUrl"`  // 拉起小程序展示的头像，必填
	NickName string `json:"nickName"` // 拉起小程序展示的昵称，必填
}

// SignForMiniProgram 生成小程序签名
func SignForMiniProgram(param *MiniProgramReq, secret *client.Secret, opts ...client.Options) (url.Values, error) {
	fmt.Printf("SignForMiniProgram...\n")

	if param.FaceUrl == "" {
		return nil, fmt.Errorf("缺少faceUrl参数")
	}
	if param.NickName == "" {
		return nil, fmt.Errorf("缺少nickName参数")
	}
	fmt.Printf("SignForMiniProgram go on...\n")

	param.AddExt("faceUrl", param.FaceUrl)
	param.AddExt("nickName", param.NickName)

	opts = append([]client.Options{client.WithSigner(codec.SignerMd5Fixed)}, opts...)
	optStr, _ := json.Marshal(opts)
	fmt.Printf("SignForMiniProgram opts:[%s]\n", optStr)
	return Sign(&param.Param, secret, opts...)
}

// Sign 计算签名，将返回拼接在url后发起请求即可,流程调用使用
func Sign(param *client.Param, secret *client.Secret, opts ...client.Options) (url.Values, error) {
	fmt.Printf("Sign...\n")

	if param.LivePlatId == "" {
		return nil, fmt.Errorf("缺少LivePlatId参数")
	}

	opt := client.Option{}
	for _, v := range opts {
		v(&opt)
	}
	optStr, _ := json.Marshal(opt)
	fmt.Printf("Sign opts:[%s]\n", optStr)

	if err := opt.Check(); err != nil {
		return nil, err
	}
	fmt.Printf("Sign Check pass\n")

	userByte, err := codec.GetSerializer(opt.Serializer).Marshal(param.User)
	if err != nil {
		return nil, err
	}
	fmt.Printf("Sign GetSerializer userByte:[%s]\n", userByte)

	code, err := codec.GetCoder(opt.Coder).Encrypt(userByte, secret.SecKey)
	if err != nil {
		fmt.Printf("Sign GetCoder err:[%#v]\n", err)

		return nil, err
	}
	fmt.Printf("Sign GetCoder\n")

	kvs := param.FixToKVs()
	kvs["code"] = string(code)
	fmt.Println("code:", kvs["code"])
	sig := codec.GetSigner(opt.Signer).Sign(kvs, secret.SigKey)
	kvs["sig"] = sig
	fmt.Println("sig:", sig)

	t := make(url.Values, len(kvs))
	for k, v := range kvs {
		t.Add(k, v)
	}

	return t, nil
}

// ReverseSign 反绑用
func ReverseSign(reverseParam *client.ReverseParam, secret *client.Secret, opts ...client.Options) (url.Values, error) {
	fmt.Printf("ReverseSign...\n")
	opts = append([]client.Options{client.WithSigner(codec.SignerMd5Reverse)}, opts...)

	opt := client.Option{}
	for _, v := range opts {
		v(&opt)
	}
	optStr, _ := json.Marshal(opt)
	fmt.Printf("ReverseSign opts:[%s]\n", optStr)

	if err := opt.Check(); err != nil {
		return nil, err
	}
	fmt.Printf("ReverseSign Check pass\n")

	userByte, err := codec.GetSerializer(opt.Serializer).Marshal(reverseParam.GameUserInfo)
	if err != nil {
		return nil, err
	}
	fmt.Printf("ReverseSign GetSerializer userByte:[%s]\n", userByte)

	code, err := codec.GetCoder(opt.Coder).Encrypt(userByte, secret.SecKey)
	if err != nil {
		fmt.Printf("ReverseSign GetCoder err:[%#v]\n", err)

		return nil, err
	}
	fmt.Printf("ReverseSign code:[%s]\n", code)

	kvs := make(map[string]string, 0)
	kvs["code"] = string(code)
	kvs["nonce"] = reverseParam.Nonce
	kvs["t"] = cast.ToString(reverseParam.TimeStamp)
	sig := codec.GetSigner(opt.Signer).Sign(kvs, secret.SigKey)
	kvs["sig"] = sig
	fmt.Printf("ReverseSign sig:[%s]\n", kvs["sig"])

	t := make(url.Values, len(kvs))
	for k, v := range kvs {
		t.Add(k, v)
	}

	return t, nil
}
