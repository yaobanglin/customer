package main

import (
	"customer/model"
	"customer/server/biz"
	"customer/server/dao"
	"customer/utils"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/haming123/wego/worm"
	"github.com/jander/golog/logger"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

type user struct {
	Id       string `json:"id"`
	Wxid     string `json:"wxid"`
	Wxname   string `json:"wxname"`
	Status   string `json:"status"`
	Payment  string `json:"payment"`
	Diygroup string `json:"diygroup"`
	Lasttime string `json:"lasttime"`
}

type records struct {
	Records []user `json:"RECORDS"`
}

func main() {
	// importData()
	// importData1()
	fmt.Println(strconv.FormatFloat(1.23, 'f', -1, 64))
	fmt.Println(strconv.FormatFloat(1, 'f', -1, 64))
	fmt.Println(strconv.FormatFloat(1.1, 'f', -1, 64))
	fmt.Println(strconv.FormatFloat(1.11, 'f', -1, 64))
	fmt.Println(strconv.FormatFloat(1.111, 'f', -1, 64))
	fmt.Println(strconv.FormatFloat(1.1111, 'f', -1, 64))
	fmt.Println(strconv.FormatFloat(1.11121, 'f', -1, 64))
	// fmt.Printf(".4f", 1.234)
	// fmt.Printf(".4f", 1.1)
	// fmt.Printf(".4f", 1)
	// sleep := 180 * int64(time.Second) / int64(384)
	// // sleep = 2000000000
	// fmt.Printf("%d\n", sleep)
	// fmt.Printf("%d\n", int(math.Min(float64(sleep), float64(time.Second))))
}

func switchType(group string) int16 {
	group = strings.TrimSpace(group)
	v, _ := strconv.ParseInt(group, 10, 64)
	switch v {
	case 22:
		return model.CustomerTypeSell
	case 11, 33:
		return model.CustomerTypeBuy
	}
	return 0
}

func importData() {
	bytes, err := os.ReadFile("users.json")
	if err != nil {
		logger.Error(err)
		return
	}
	var data *records
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		logger.Error(err)
		return
	}
	transformer := simplifiedchinese.GBK.NewDecoder()
	for _, it := range data.Records {
		_type := switchType(it.Diygroup)
		if _type == 0 {
			continue
		}
		if len(it.Wxname) > 0 {
			bytes, err := base64.StdEncoding.DecodeString(it.Wxname)
			if err == nil {
				bytes, _, err = transform.Bytes(transformer, bytes)
				if err == nil {
					it.Wxname = string(bytes)
				}
			}
		}

		amount, err := strconv.ParseFloat(it.Payment, 10)
		if err != nil {
			logger.Error(err)
			break
		}
		it.Payment = utils.FormatFloat(amount)
		amount, err = strconv.ParseFloat(it.Payment, 10)
		if err != nil {
			logger.Error(err)
			break
		}
		m := biz.CustomerFindByUniqueId(it.Wxid)
		if m == nil {
			m = &model.Customer{
				UniqueId:        it.Wxid,
				Name:            it.Wxname,
				Type:            _type,
				Group:           fmt.Sprintf("%d", _type),
				ClientAccountId: 10001,
				Updated:         time.Now(),
				Created:         time.Now(),
				Status:          model.CustomerStatusOn,
			}
			_, err = biz.CustomerCreate(m, amount)
			if err != nil {
				logger.Error(err)
				break
			}
		} else {
			// dao.GetCustomerDao().UpdateName(it.Wxname, m.Id)
			_, err = worm.Model(&model.CustomerAmount{
				Amount: amount,
			}).ID(m.Id).OmitALL().AddField("amount").Update()
			if err != nil {
				logger.Error(err)
				break
			}
			up := &model.Customer{
				Id:     m.Id,
				Type:   _type,
				Group:  fmt.Sprintf("%d", _type),
				Status: model.CustomerStatusOn,
			}
			err := dao.GetCustomerDao().Update(up)
			if err != nil {
				logger.Error(err)
				break
			}
		}
	}
}

func importData1() {
	data := `CN+276+its&心悦=3=对接群,24596908512@chatroom,16877.4238
	【GS42】S--IT大山雅美9-西宸国内苹果收卡群,48162051769@chatroom,29648.5548
	大山【IT-B01】-鱼泡泡-对接群,24963891690@chatroom,-654.69
	大山【IT-B25】-带头美卡对接群,20388812866@chatroom,76
	【Y-B114】雅美-ST- liuqg29代充对接群,22647730901@chatroom,35000
	【X-A36】小耳朵-Amazon,20494921014@chatroom,51
	【Y-B36】雅美-xiaomi999998 代冲群,23705132023@chatroom,164.03
	宇宙之光-650iTunes-慢卡,18269356371@chatroom,147666.03
	B-95-AE,23851607064@chatroom,2818
	A-026(AE3779-500）,24949781077@chatroom,1575
	A-042(AE VS）,23738319532@chatroom,380
	A-053,21956218775@chatroom,2000.4
	CN-105-dream*大鼻子-对接,25048186983@chatroom,18831.72
	A-068香草,24734323940@chatroom,278.4
	CN-384-dream*鼻哥-对接,23521523744@chatroom,-2047.1
	宇宙之光146-AE D200,25646229651@chatroom,750
	宇宙之光207-VIP泡桑 VS,38712355701@chatroom,3217
	雅美【Y-B36】-王晓阳513-代冲代充群,25155718826@chatroom,723.7216
	宇宙之光-996 谷歌发卡G31,34675560510@chatroom,-485.05
	宇宙之光-156 宇宙之光 雷蛇代充,49347859812@chatroom,78.76
	【X-N11】宇宙993 杰森雷蛇,47544747109@chatroom,995.75
	宇宙之光-667-TF-iT葡萄牙/墨西哥,47627665330@chatroom,418.21
	宇宙之光--美亚365,48163065800@chatroom,410.25
	【Y-B69】雅美-XG 一分利 代充对接群,48624157917@chatroom,326.1344
	宇宙之光--美亚369,38887839856@chatroom,757
	刘飞飞-美亚卡图#002,48760669618@chatroom,5516.05
	【Y-B166】-雨中的大猫 雅美 代充,49558665061@chatroom,472.0146
	宇宙之光-680-酷酷对接群BS-30-宇宙,34458593177@chatroom,-42.5
	宇宙之光-新人乙美亚马逊,23983013992@chatroom,54.5
	A-011,25426762473@chatroom,-1580
	A408amazon&itunes 慢卡美亚天天供卡,23248115575@chatroom,-480
	X---A 000037   AM,22771812202@chatroom,-2038
	X-A026 Xbox ae无限,25309539421@chatroom,-3377.5
	A-092 itnues对接群,17988636161@chatroom,-24.5
	宇宙之光30-NK,21835596076@chatroom,-14490`
	rows := strings.Split(data, `
	`)
	for _, row := range rows {
		row = strings.TrimSpace(row)
		columns := strings.Split(row, ",")
		amount, err := strconv.ParseFloat(columns[2], 10)
		if err != nil {
			logger.Error(columns)
			continue
		}
		m := &model.Customer{
			UniqueId:        columns[1],
			Name:            columns[0],
			Type:            1,
			Group:           "1",
			ClientAccountId: 10001,
			Status:          model.CustomerStatusOn,
			Updated:         time.Now(),
			Created:         time.Now(),
		}
		// logger.Debug(m, amount)
		_, err = biz.CustomerCreate(m, amount)
		if err != nil {
			logger.Error(err)
			continue
		}
	}

}
