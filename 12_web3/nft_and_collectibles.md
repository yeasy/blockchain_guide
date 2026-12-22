## NFT 与数字收藏品

### 概述

NFT（非同质化代币，Non-Fungible Token）是具有唯一标识、不可互换的链上代币。同一种 ERC-20 代币的每个单位完全相同，而每个 NFT 都有自己的标识和属性。NFT 可以代表链上凭证及其约定权益，但持有 NFT 不等于拥有底层作品、实物资产或知识产权。

### 1. 与 ERC-20 的本质区别

| 特性 | ERC-20 代币 | NFT (ERC-721) |
|------|-----------|--------------|
| 同质性 | 同一合约内完全同质，可互换 | 非同质，每个唯一 |
| 转账 | 任意数量 | 一次一个，不可分割 |
| 识别 | 通过数量识别 | 通过 Token ID 识别 |
| 应用场景 | 货币、支付 | 艺术品、收藏、游戏资产 |
| 智能合约标准 | ERC-20 | ERC-721, ERC-1155 |

### 2. NFT 的技术标准

#### 2.1 ERC-721 标准

ERC-721 用 `tokenId` 在合约内唯一标识一个代币。

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

interface IERC165 {
    function supportsInterface(bytes4 interfaceId) external view returns (bool);
}

// ERC-721 核心接口。name/symbol/tokenURI 属于 IERC721Metadata 扩展。
interface IERC721 is IERC165 {
    event Transfer(address indexed from, address indexed to, uint256 indexed tokenId);
    event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId);
    event ApprovalForAll(address indexed owner, address indexed operator, bool approved);

    function balanceOf(address owner) external view returns (uint256 balance);
    function ownerOf(uint256 tokenId) external view returns (address owner);
    function approve(address to, uint256 tokenId) external;
    function getApproved(uint256 tokenId) external view returns (address operator);
    function setApprovalForAll(address operator, bool approved) external;
    function isApprovedForAll(address owner, address operator) external view returns (bool);
    function transferFrom(address from, address to, uint256 tokenId) external;
    function safeTransferFrom(address from, address to, uint256 tokenId) external;
    function safeTransferFrom(address from, address to, uint256 tokenId, bytes calldata data) external;
}

interface IERC721Metadata is IERC721 {
    function name() external view returns (string memory);
    function symbol() external view returns (string memory);
    function tokenURI(uint256 tokenId) external view returns (string memory);
}
```

**最小实现示例（仅所有者可铸造）**：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC721} from "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

contract SimpleCollectible is ERC721, Ownable {
    uint256 private nextTokenId = 1;
    string private baseTokenURI;

    constructor(string memory baseURI_) ERC721("Simple Collectible", "SCOL") Ownable(msg.sender) {
        baseTokenURI = baseURI_;
    }

    function safeMint(address to) external onlyOwner returns (uint256 tokenId) {
        tokenId = nextTokenId++;
        _safeMint(to, tokenId);
    }

    function _baseURI() internal view override returns (string memory) {
        return baseTokenURI;
    }
}
```

#### 2.2 ERC-1155 标准

一个 ERC-1155 合约可以同时发行同质化和非同质化代币，批量操作可降低 Gas 消耗。

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

// ERC-1155 核心接口节选；实际开发应直接使用 OpenZeppelin 的 IERC1155/ERC1155。
interface IERC1155 {
    event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value);
    event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values);
    event ApprovalForAll(address indexed account, address indexed operator, bool approved);

    // 查询余额
    function balanceOf(address account, uint256 id) external view returns (uint256);

    // 批量查询余额
    function balanceOfBatch(address[] calldata accounts, uint256[] calldata ids)
        external view returns (uint256[] memory);

    // 转账
    function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes calldata data) external;

    // 批量转账
    function safeBatchTransferFrom(
        address from,
        address to,
        uint256[] calldata ids,
        uint256[] calldata amounts,
        bytes calldata data
    ) external;

    // 授权全部代币
    function setApprovalForAll(address operator, bool approved) external;

    // 检查授权
    function isApprovedForAll(address account, address operator) external view returns (bool);
}
```

**ERC-1155 的优势**：
- 一个合约可管理多种资产，包括 NFT、同质化代币和半同质化代币。
- 一笔交易可处理多个 ID，Gas 费用更低。
- 适合管理武器、皮肤、货币等游戏资源。

### 3. NFT 元数据标准

NFT 对应的图片、视频、文本通常保存在链外（如 IPFS），智能合约只提供指向元数据的 URI。

#### 3.1 标准元数据格式

ERC-721 的可选元数据扩展用 JSON 描述资产，规定了 `name`、`description` 和 `image` 三个字段；下例中的 `attributes` 是交易市场普遍采用的约定。

```json
{
  "name": "Demo Ape #1",
  "description": "A sample digital collectible",
  "image": "ipfs://<image-CID>",
  "attributes": [
    {
      "trait_type": "Background",
      "value": "Blue"
    },
    {
      "trait_type": "Fur",
      "value": "Tan"
    },
    {
      "trait_type": "Eyes",
      "value": "Blue Beams"
    },
    {
      "trait_type": "Mouth",
      "value": "Bored"
    },
    {
      "trait_type": "Rarity Score",
      "value": 8.5
    }
  ]
}
```

#### 3.2 使用链外存储保存元数据

```javascript
// 伪代码：使用当前存储服务的官方 SDK 或 HTTP API。
// NFT.Storage Classic 的免费上传/API/SDK 已停止接受新上传，不应作为新项目模板。
async function uploadMetadata(storage, imageFile) {
  const imageCid = await storage.uploadFile(imageFile);

  const metadata = {
    name: "My NFT",
    description: "A beautiful digital art",
    image: `ipfs://${imageCid}`,
    attributes: [
      { trait_type: "Color", value: "Blue" },
      { trait_type: "Rarity", value: "Rare" }
    ]
  };

  const metadataCid = await storage.uploadJson(metadata);
  return `ipfs://${metadataCid}`;
}
```

合约的 `tokenURI` 应返回内容寻址的元数据 URI。生产项目应在多处存储或固定（pin）副本，避免依赖单一网关或服务。

### 4. NFT 应用场景

#### 4.1 数字艺术品与收藏品

用户可以在 OpenSea、Blur 等市场交易 NFT，其中 OpenSea 还支持不写代码直接创建 NFT。

**特点**：
- 作品各有特征，稀有程度不同。
- 价格由社区交易形成。
- 可声明版税，艺术家能否从转售中分成取决于市场是否执行。

**代码示例 - 声明版税的 NFT**：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC721} from "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import {ERC721Royalty} from "@openzeppelin/contracts/token/ERC721/extensions/ERC721Royalty.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

contract RoyaltyCollectible is ERC721Royalty, Ownable {
    uint256 private nextTokenId = 1;

    constructor(address royaltyReceiver)
        ERC721("Royalty Collectible", "RCL")
        Ownable(msg.sender)
    {
        // 500 = 5%，OpenZeppelin ERC2981 默认分母为 10000。
        _setDefaultRoyalty(royaltyReceiver, 500);
    }

    function safeMint(address to) external onlyOwner returns (uint256 tokenId) {
        tokenId = nextTokenId++;
        _safeMint(to, tokenId);
    }
}
```

ERC-2981 只让市场通过 `royaltyInfo(tokenId, salePrice)` 查询收款地址和金额，既不转移资金，也不强制付款，版税由支持该标准的市场在结算时支付。

#### 4.2 游戏资产

链上游戏（GameFi）常用 NFT 表示游戏内物品。玩家如何使用和转让这些物品，以及物品在游戏中的效力，由合约、游戏规则和服务条款决定。

**示例架构**：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC1155} from "@openzeppelin/contracts/token/ERC1155/ERC1155.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

contract GameAsset is ERC1155, Ownable {
    enum AssetType { Weapon, Armor, Consumable }

    uint256 private nextAssetId = 1;
    mapping(uint256 => AssetType) public assetTypes;
    mapping(uint256 => uint256) public assetStats;  // 攻击力、防御力等

    constructor(string memory baseURI) ERC1155(baseURI) Ownable(msg.sender) {}

    function mintWeapon(address to, uint256 damage) external onlyOwner returns (uint256 assetId) {
        assetId = nextAssetId++;
        assetTypes[assetId] = AssetType.Weapon;
        assetStats[assetId] = damage;

        _mint(to, assetId, 1, "");
    }

    // 只能由游戏运营方调用；若开放给持有者，玩家可以任意提高装备数值
    function upgradeAsset(uint256 assetId, uint256 increaseStats) external onlyOwner {
        require(assetId > 0 && assetId < nextAssetId, "Unknown asset");
        assetStats[assetId] += increaseStats;
    }
}
```

#### 4.3 身份与凭证

例如学位证书、会员证等。

**特点**：
- 任何人都可以在链上核对凭证由哪个地址签发、当前由谁持有，但签发内容是否真实仍取决于签发方。
- 会员证等凭证可以转让；学位证书这类与个人绑定的凭证应限制转让，可采用 [ERC-5192](https://eips.ethereum.org/EIPS/eip-5192) 灵魂绑定代币（Soulbound Token，SBT）。

#### 4.4 域名和地址

ENS（Ethereum Name Service）把易读的域名解析为钱包地址，解析结果由域名所有者设置。下面的简化合约直接返回域名代币的当前持有者。

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC721} from "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

contract SimpleDomainNFT is ERC721, Ownable {
    uint256 private nextTokenId = 1;
    mapping(string => uint256) public domainToTokenId;
    mapping(uint256 => string) public tokenDomains;

    event DomainRegistered(string domain, address indexed owner);

    constructor() ERC721("Simple Domain", "SDOM") Ownable(msg.sender) {}

    function registerDomain(string memory domain, address to) external onlyOwner returns (uint256 tokenId) {
        require(bytes(domain).length > 0, "Invalid domain");
        require(domainToTokenId[domain] == 0, "Domain taken");

        tokenId = nextTokenId++;
        domainToTokenId[domain] = tokenId;
        tokenDomains[tokenId] = domain;
        _safeMint(to, tokenId);

        emit DomainRegistered(domain, to);
    }

    function resolveDomain(string memory domain) public view returns (address) {
        uint256 tokenId = domainToTokenId[domain];
        require(tokenId != 0, "Domain not registered");
        return ownerOf(tokenId);
    }
}
```

### 5. NFT 市场合约

二级市场允许持有者之间交易 NFT。

**简单的 NFT 市场实现**（未处理版税和手续费）：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC721} from "@openzeppelin/contracts/token/ERC721/IERC721.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract NFTMarketplace is ReentrancyGuard {
    struct Listing {
        address seller;
        uint256 price;
    }

    IERC721 public immutable nft;
    mapping(uint256 => Listing) public listings;
    mapping(address => uint256) public proceeds;

    event Listed(uint256 indexed tokenId, address indexed seller, uint256 price);
    event Sold(uint256 indexed tokenId, address indexed seller, address indexed buyer, uint256 price);
    event Unlisted(uint256 indexed tokenId);
    event ProceedsWithdrawn(address indexed seller, uint256 amount);

    constructor(IERC721 nft_) {
        nft = nft_;
    }

    // 卖家上架 NFT
    function list(uint256 tokenId, uint256 price) external {
        require(price > 0, "Invalid price");
        require(nft.ownerOf(tokenId) == msg.sender, "Not owner");
        require(
            nft.getApproved(tokenId) == address(this) ||
                nft.isApprovedForAll(msg.sender, address(this)),
            "Marketplace not approved"
        );

        listings[tokenId] = Listing({
            seller: msg.sender,
            price: price
        });

        emit Listed(tokenId, msg.sender, price);
    }

    // 买家购买 NFT：检查 -> 更新状态 -> 外部交互
    function buy(uint256 tokenId) external payable nonReentrant {
        Listing memory listing = listings[tokenId];
        require(listing.seller != address(0), "Not listed");
        require(msg.value == listing.price, "Wrong payment");

        delete listings[tokenId];
        proceeds[listing.seller] += msg.value;

        nft.safeTransferFrom(listing.seller, msg.sender, tokenId);

        emit Sold(tokenId, listing.seller, msg.sender, listing.price);
    }

    // 卖家撤销上架
    function unlist(uint256 tokenId) external {
        require(listings[tokenId].seller == msg.sender, "Not seller");
        delete listings[tokenId];
        emit Unlisted(tokenId);
    }

    // 提款模式避免购买流程中直接向卖家转账
    function withdrawProceeds() external nonReentrant {
        uint256 amount = proceeds[msg.sender];
        require(amount > 0, "No proceeds");

        proceeds[msg.sender] = 0;
        (bool ok, ) = payable(msg.sender).call{value: amount}("");
        require(ok, "Withdraw failed");

        emit ProceedsWithdrawn(msg.sender, amount);
    }
}
```

卖家转出 NFT 后，原挂单仍留在合约中。如果 NFT 日后回到卖家手中且授权仍然有效，他人就可以按旧价格买走。实际项目应为挂单设置有效期，并提醒卖家先撤单再转出。

### 6. NFT 的风险和挑战

**技术风险**：
- 智能合约漏洞可能导致资产被盗。
- IPFS 节点停止固定内容或中心化服务器关闭后，元数据链接会失效。
- NFT 经跨链桥转移时可能丢失。

**市场风险**：
- 价格波动剧烈，投机成分大。
- 洗售交易（Wash Trading）通过自买自卖虚增成交量、抬高价格。
- 地板价（Floor Price，最低挂单价）可能长期低迷。

**法律风险**：
- 持有 NFT 不等于拥有版权。
- 监管要求尚不确定。
- 税务处理复杂。

### 7. 最佳实践

1. **使用经审计的标准库**：直接继承 OpenZeppelin 等库的 ERC-721/ERC-1155 实现，不自行重写。

2. **元数据持久化**：使用内容寻址 URI，并通过多节点 pinning、Filecoin、Arweave 等保留备份。

3. **版税支持**：实现 ERC-2981，便于兼容的市场查询版税信息。

4. **谨慎选择升级机制**：代理模式便于修复漏洞，但升级权限持有者也能改变合约行为，应由多签或时间锁控制，并向持有者公开。

NFT 应用并不限于代币合约，元数据存储、市场结算和资产附带的权利都会影响持有者的实际权益。
