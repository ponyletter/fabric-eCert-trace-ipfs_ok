package chaincode

/*
定义用户结构体
用户ID
用户类型
实名认证信息哈希,例如用户注册的姓名、身份证号、手机号、注册平台同意协议签名的哈希
电子证照列表
*/
type User struct {
	UserID       string   `json:"userID"`
	UserType     string   `json:"userType"`
	RealInfoHash string   `json:"realInfoHash"`
	FruitList    []*Fruit `json:"fruitList"`
}

/*
定义电子证照结构体
溯源码
个人用户输入
政务部门输入
企业组织输入
技术支撑实体输入
*/
type Fruit struct {
	Traceability_code string        `json:"traceability_code"`
	Farmer_input      Farmer_input  `json:"farmer_input"`
	Factory_input     Factory_input `json:"factory_input"`
	Driver_input      Driver_input  `json:"driver_input"`
	Shop_input        Shop_input    `json:"shop_input"`
}

// HistoryQueryResult structure used for handling result of history query
type HistoryQueryResult struct {
	Record    *Fruit `json:"record"`
	TxId      string `json:"txId"`
	Timestamp string `json:"timestamp"`
	IsDelete  bool   `json:"isDelete"`
}

/*
个人用户
电子证照的溯源码，一物一码，主打高端市场（自动生成）
- **姓名**：个人用户的正式名称。
- **身份证号**：唯一的个人身份标识。
- **联系方式**：电话号码或电子邮件地址。
- **住址**：个人居住地址。
- **出生日期**：个人出生年月日。
- **性别**：男/女。
- **电子证照类型**：如身份证、护照、驾驶证等。
- **证照有效期**：电子证照的有效期限。
- **发证机关**：颁发电子证照的政务部门。
*/
type Farmer_input struct {
	Fa_fruitName    string `json:"fa_fruitName"`
	Fa_origin       string `json:"fa_origin"`
	Fa_plantTime    string `json:"fa_plantTime"`
	Fa_pickingTime  string `json:"fa_pickingTime"`
	Fa_farmerName   string `json:"fa_farmerName"`
	Fa_Txid         string `json:"fa_txid"`
	Fa_Timestamp    string `json:"fa_timestamp"`
	Fa_IPFSCID      string `json:"fa_ipfscid"`
	Fa_IPFSFileName string `json:"fa_ipfsfilename"`
}

/*
政务部门
- **部门名称**：政务部门的正式名称。
- **部门代码**：唯一的部门标识码。
- **地址**：部门所在地地址。
- **联系电话**：部门的联系电话。
- **官方网站**：部门的官方网站地址。
- **职能描述**：部门的职能和责任范围。
- **负责人**：部门负责人的姓名。
*/
type Factory_input struct {
	Fac_productName     string `json:"fac_productName"`
	Fac_productionbatch string `json:"fac_productionbatch"`
	Fac_productionTime  string `json:"fac_productionTime"`
	Fac_factoryName     string `json:"fac_factoryName"`
	Fac_contactNumber   string `json:"fac_contactNumber"`
	Fac_Txid            string `json:"fac_txid"`
	Fac_Timestamp       string `json:"fac_timestamp"`
	Fac_IPFSCID         string `json:"fac_ipfscid"`
	Fac_IPFSFileName    string `json:"fac_ipfsfilename"`
}

/*
企业组织
- **企业名称**：正式注册的企业名称。
- **企业代码**：如统一社会信用代码。
- **法人代表**：企业法人的姓名。
- **成立日期**：企业成立的时间。
- **注册资本**：企业的注册资本。
- **经营范围**：企业注册的经营范围。
- **地址**：企业注册地址。
- **联系方式**：企业的联系电话和电子邮件。
*/
type Driver_input struct {
	Dr_name         string `json:"dr_name"`
	Dr_age          string `json:"dr_age"`
	Dr_phone        string `json:"dr_phone"`
	Dr_carNumber    string `json:"dr_carNumber"`
	Dr_transport    string `json:"dr_transport"`
	Dr_Txid         string `json:"dr_txid"`
	Dr_Timestamp    string `json:"dr_timestamp"`
	Dr_IPFSCID      string `json:"dr_ipfscid"`
	Dr_IPFSFileName string `json:"dr_ipfsfilename"`
}

/*
技术支撑实体
- **实体名称**：技术支撑实体的名称。
- **服务类型**：提供的技术服务类型，如区块链节点运营、加密服务等。
- **技术标准**：遵循的技术标准和协议。
- **服务范围**：服务的覆盖范围。
- **安全认证**：持有的相关安全认证。
- **联系方式**：实体的联系信息。
*/
type Shop_input struct {
	Sh_storeTime    string `json:"sh_storeTime"`
	Sh_sellTime     string `json:"sh_sellTime"`
	Sh_shopName     string `json:"sh_shopName"`
	Sh_shopAddress  string `json:"sh_shopAddress"`
	Sh_shopPhone    string `json:"sh_shopPhone"`
	Sh_Txid         string `json:"sh_txid"`
	Sh_Timestamp    string `json:"sh_timestamp"`
	Sh_IPFSCID      string `json:"sh_ipfscid"`
	Sh_IPFSFileName string `json:"sh_ipfsfilename"`
}


/*
### 其他相关实体属性
- **实体名称**：如法院、仲裁机构、教育培训机构等。
- **实体类型**：实体的分类，如司法机关、教育机构等。
- **职能描述**：实体的职能和作用。
- **地址**：实体所在地地址。
- **联系方式**：实体的联系电话和电子邮件。
- **负责人**：实体的负责人姓名。
这些属性可以根据具体的业务需求进行调整和扩展，以确保系统能够满足不同实体的信息记录和溯源需求。
*/