<template>
  <div class="trace-container">
    <el-input v-model="input" placeholder="请输入溯源码查询" style="width: 300px;margin-right: 15px;" />
    <el-button type="primary" plain @click="FruitInfo"> 查询 </el-button>
    <el-button type="success" plain @click="AllFruitInfo"> 获取所有电子证照信息 </el-button>
    <el-table
      :data="tracedata"
      style="width: 100%"
    >
      <el-table-column type="expand">
        <template slot-scope="props">
          <el-form label-position="left" inline class="demo-table-expand">
            <div><span class="trace-text" style="color: #67C23A;">电子证照信息</span></div>
            <el-form-item label="电子证照类型：">
              <span>{{ props.row.farmer_input.fa_fruitName }}</span>
            </el-form-item>
            <el-form-item label="身份证号：">
              <span>{{ props.row.farmer_input.fa_origin }}</span>
            </el-form-item>
            <el-form-item label="性别：">
              <span>{{ props.row.farmer_input.fa_plantTime }}</span>
            </el-form-item>
            <el-form-item label="联系电话：">
              <span>{{ props.row.farmer_input.fa_pickingTime }}</span>
            </el-form-item>
            <el-form-item label="个人用户名称：">
              <span>{{ props.row.farmer_input.fa_farmerName }}</span>
            </el-form-item>
            <el-form-item v-show="props.row.farmer_input.fa_ipfscid" label="附件IPFSCID：">
              <el-link type="success" @click="GetIPFSFile(props.row.farmer_input.fa_ipfscid,props.row.farmer_input.fa_ipfsfilename)">{{ props.row.farmer_input.fa_ipfscid }}</el-link>
            </el-form-item>
            <el-form-item label="区块链交易ID：">
              <span>{{ props.row.farmer_input.fa_txid }}</span>
            </el-form-item>
            <el-form-item label="区块链交易时间：">
              <span>{{ props.row.farmer_input.fa_timestamp }}</span>
            </el-form-item>
            <div><span class="trace-text" style="color: #409EFF;">政务部门信息</span></div>
            <el-form-item label="部门名称：">
              <span>{{ props.row.factory_input.fac_productName }}</span>
            </el-form-item>
            <el-form-item label="部门代码：">
              <span>{{ props.row.factory_input.fac_productionbatch }}</span>
            </el-form-item>
            <el-form-item label="地址：">
              <span>{{ props.row.factory_input.fac_productionTime }}</span>
            </el-form-item>
            <el-form-item label="负责人：">
              <span>{{ props.row.factory_input.fac_factoryName }}</span>
            </el-form-item>
            <el-form-item label="联系电话：">
              <span>{{ props.row.factory_input.fac_contactNumber }}</span>
            </el-form-item>
            <el-form-item v-show="props.row.factory_input.fac_ipfscid" label="附件IPFSCID：">
              <el-link type="success" @click="GetIPFSFile(props.row.factory_input.fac_ipfscid,props.row.factory_input.fac_ipfsfilename)">{{ props.row.factory_input.fac_ipfscid }}</el-link>
            </el-form-item>
            <el-form-item label="区块链交易ID：">
              <span>{{ props.row.factory_input.fac_txid }}</span>
            </el-form-item>
            <el-form-item label="区块链交易时间：">
              <span>{{ props.row.factory_input.fac_timestamp }}</span>
            </el-form-item>
            <div><span class="trace-text" style="color: #E6A23C;">企业组织</span></div>
            <el-form-item label="企业名称：">
              <span>{{ props.row.driver_input.dr_name }}</span>
            </el-form-item>
            <el-form-item label="企业代码：">
              <span>{{ props.row.driver_input.dr_age }}</span>
            </el-form-item>
            <el-form-item label="成立日期：">
              <span>{{ props.row.driver_input.dr_phone }}</span>
            </el-form-item>
            <el-form-item label="地址：">
              <span>{{ props.row.driver_input.dr_carNumber }}</span>
            </el-form-item>
            <el-form-item label="联系方式：">
              <span>{{ props.row.driver_input.dr_transport }}</span>
            </el-form-item>
            <el-form-item v-show="props.row.driver_input.dr_ipfscid" label="附件IPFSCID：">
              <el-link type="success" @click="GetIPFSFile(props.row.driver_input.dr_ipfscid,props.row.driver_input.dr_ipfsfilename)">{{ props.row.driver_input.dr_ipfscid }}</el-link>
            </el-form-item>
            <el-form-item label="区块链交易ID：">
              <span>{{ props.row.driver_input.dr_txid }}</span>
            </el-form-item>
            <el-form-item label="区块链交易时间：">
              <span>{{ props.row.driver_input.dr_timestamp }}</span>
            </el-form-item>
            <div><span class="trace-text" style="color: #909399;">技术支撑实体</span></div>
            <el-form-item label="实体名称：">
              <span>{{ props.row.shop_input.sh_storeTime }}</span>
            </el-form-item>
            <el-form-item label="服务类型：">
              <span>{{ props.row.shop_input.sh_sellTime }}</span>
            </el-form-item>
            <el-form-item label="安全认证等级：">
              <span>{{ props.row.shop_input.sh_shopName }}</span>
            </el-form-item>
            <el-form-item label="地址：">
              <span>{{ props.row.shop_input.sh_shopAddress }}</span>
            </el-form-item>
            <el-form-item label="联系方式：">
              <span>{{ props.row.shop_input.sh_shopPhone }}</span>
            </el-form-item>
            <el-form-item v-show="props.row.shop_input.sh_ipfscid" label="附件IPFSCID：">
              <el-link type="success" @click="GetIPFSFile(props.row.shop_input.sh_ipfscid,props.row.shop_input.sh_ipfsfilename)">{{ props.row.shop_input.sh_ipfscid }}</el-link>
            </el-form-item>
            <el-form-item label="区块链交易ID：">
              <span>{{ props.row.shop_input.sh_txid }}</span>
            </el-form-item>
            <el-form-item label="区块链交易时间：">
              <span>{{ props.row.shop_input.sh_timestamp }}</span>
            </el-form-item>
          </el-form>
        </template>
      </el-table-column>
      <el-table-column
        label="溯源码"
        prop="traceability_code"
      />
      <el-table-column
        label="电子证照名称"
        prop="farmer_input.fa_fruitName"
      />
      <el-table-column
        label="电子证照采摘时间"
        prop="farmer_input.fa_pickingTime"
      />
    </el-table>
  </div>
</template>

<script>
import { mapGetters } from 'vuex'
import { getFruitInfo, getFruitList, getAllFruitInfo, getFruitHistory, ipfsDownload } from '@/api/trace'
export default {
  name: 'Trace',
  data() {
    return {
      tracedata: [],
      loading: false,
      input: ''
    }
  },
  computed: {
    ...mapGetters([
      'name',
      'userType'
    ])
  },
  created() {
    getFruitList().then(res => {
      this.tracedata = JSON.parse(res.data).filter(item => item.traceability_code !== '')
    })
  },
  methods: {
    GetIPFSFile(cid, filename) {
      var formData = new FormData()
      formData.append('cid', cid)
      formData.append('filename', filename)

      const ipfsDownloadIp = process.env.VUE_APP_IPFS_DOWNLOAD_IP
      const ipfsDownloadPort = process.env.VUE_APP_IPFS_DOWNLOAD_PORT

      if (!ipfsDownloadIp || !ipfsDownloadPort) {
        // 169:23 error Strings must use singlequote  quotes
        console.error('IPFS 下载 IP 或端口未在环境变量中配置！请检查 .env 文件。')
        this.$message.error('IPFS 下载服务配置错误，请联系管理员。')
        return
      }

      ipfsDownload(formData).then(res => {
        window.open(`http://${ipfsDownloadIp}:${ipfsDownloadPort}/download?filename=` + res.data)
      }).catch(error => {
        // 178:23 error Strings must use singlequote  quotes
        console.error('IPFS 文件下载失败:', error)
        this.$message.error('IPFS 文件下载失败，请稍后重试。')
      })
    },
    AllFruitInfo() {
      getAllFruitInfo().then(res => {
        this.tracedata = JSON.parse(res.data).filter(item => item.traceability_code !== '')
      })
    },
    FruitHistory() {
      getFruitHistory().then(res => {
        console.log(res)
      })
    },
    FruitInfo() {
      var formData = new FormData()
      formData.append('traceability_code', this.input)
      getFruitInfo(formData).then(res => {
        if (res.code === 200) {
          console.log(res)
          this.tracedata = []
          this.tracedata[0] = JSON.parse(res.data)
          return
        } else {
          this.$message.error('查询失败')
        }
      }).catch(error => {
        // 205:23 error Strings must use singlequote  quotes
        console.error('查询失败:', error) // 这里根据上下文改为 '查询失败'，与 $message 保持一致
        this.$message.error('查询失败，请检查网络或溯源码。')
      })
    }
  }
}
</script>

<style lang="scss" scoped>
/* 这里就是 ESLint 报错的地方，通常是前面 script 标签内容导致的问题 */
/* 尝试保持 style 标签前的空行，确保 script 块完全闭合 */

.demo-table-expand {
    font-size: 0;
  }
  .demo-table-expand label {
    width: 90px;
    color: #99a9bf;
  }
  .demo-table-expand .el-form-item {
    margin-right: 0;
    margin-bottom: 0;
    width: 50%;
  }
.trace {
  &-container {
    margin: 30px;
  }
  &-text {
    font-size: 30px;
    line-height: 46px;
  }
}
</style>
