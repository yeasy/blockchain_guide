## NFTs and Digital Collectibles

### Overview

A **non-fungible token (NFT)** has a distinct identity on a blockchain. Units of the same ERC-20 token are interchangeable, whereas each NFT has its own identifier and may have its own attributes. An NFT can serve as a credential or represent rights defined in an agreement. Ownership of the token alone does not convey ownership of the underlying work, physical asset, or intellectual property.

### 1. Key Differences from ERC-20 Tokens

| Feature | ERC-20 Tokens | NFTs (ERC-721) |
|------|-----------|--------------|
| Fungibility | Interchangeable within the same token contract | Individually identifiable |
| Transfers | Any amount | One indivisible token at a time |
| Identification | By quantity | By token ID |
| Use cases | Currency, payments | Art, collectibles, game assets |
| Smart contract standards | ERC-20 | ERC-721, ERC-1155 |

### 2. NFT Technical Standards

#### 2.1 The ERC-721 Standard

Under ERC-721, `tokenId` uniquely identifies a token within a contract.

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

interface IERC165 {
    function supportsInterface(bytes4 interfaceId) external view returns (bool);
}

// Core ERC-721 interface. name/symbol/tokenURI belong to the IERC721Metadata extension.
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

**Minimal implementation with owner-only minting**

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

#### 2.2 The ERC-1155 Standard

A single ERC-1155 contract can issue both fungible and non-fungible tokens. Batch operations can reduce gas costs.

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

// Excerpt from the core ERC-1155 interface. For development, use OpenZeppelin's IERC1155/ERC1155 directly.
interface IERC1155 {
    event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value);
    event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values);
    event ApprovalForAll(address indexed account, address indexed operator, bool approved);

    // Query a balance
    function balanceOf(address account, uint256 id) external view returns (uint256);

    // Query balances in a batch
    function balanceOfBatch(address[] calldata accounts, uint256[] calldata ids)
        external view returns (uint256[] memory);

    // Transfer tokens
    function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes calldata data) external;

    // Transfer tokens in a batch
    function safeBatchTransferFrom(
        address from,
        address to,
        uint256[] calldata ids,
        uint256[] calldata amounts,
        bytes calldata data
    ) external;

    // Set approval for all tokens
    function setApprovalForAll(address operator, bool approved) external;

    // Check approval
    function isApprovedForAll(address account, address operator) external view returns (bool);
}
```

**Advantages of ERC-1155**
- A single contract can manage multiple asset types, including NFTs, fungible tokens, and semi-fungible tokens.
- A single transaction can handle multiple token IDs, reducing gas fees.
- The standard works well for managing game resources such as weapons, skins, and currency.

### 3. NFT Metadata Standards

An NFT’s images, videos, or text often reside off-chain, for example on IPFS. The contract exposes a URI for the metadata that describes the asset.

#### 3.1 Standard Metadata Format

The optional ERC-721 metadata extension defines a JSON schema with three fields: `name`, `description`, and `image`. The `attributes` field in the example is a convention that marketplaces commonly use.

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

#### 3.2 Storing Metadata Off-Chain

```javascript
// Pseudocode: Use the official SDK or HTTP API of your current storage provider.
// NFT.Storage Classic no longer accepts new uploads through its free upload service, API, or SDK.
// Do not use it as a template for new projects.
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

The contract’s `tokenURI` should return a content-addressed URI for the metadata. Pin or store several copies to keep the content available if a gateway or service fails.

### 4. NFT Use Cases

#### 4.1 Digital Art and Collectibles

Users trade NFTs on marketplaces such as OpenSea and Blur. OpenSea also lets creators issue NFTs without writing code.

**Characteristics**
- Works have distinctive traits and varying degrees of rarity.
- Trading within the community determines prices.
- Contracts can declare royalties, but whether artists receive a share of each resale depends on the marketplace.

**Code example – An NFT that specifies royalties**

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
        // 500 = 5%. OpenZeppelin's ERC2981 uses a default denominator of 10000.
        _setDefaultRoyalty(royaltyReceiver, 500);
    }

    function safeMint(address to) external onlyOwner returns (uint256 tokenId) {
        tokenId = nextTokenId++;
        _safeMint(to, tokenId);
    }
}
```

ERC-2981 lets a marketplace query `royaltyInfo(tokenId, salePrice)` for the recipient and royalty amount. The standard neither transfers funds nor makes payment mandatory. Marketplaces that support it pay the royalty at settlement.

#### 4.2 Game Assets

Blockchain games often represent items with NFTs. Contracts, game rules, and terms of service determine how players can use and transfer an item and what it does in the game.

**Example architecture**

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC1155} from "@openzeppelin/contracts/token/ERC1155/ERC1155.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

contract GameAsset is ERC1155, Ownable {
    enum AssetType { Weapon, Armor, Consumable }

    uint256 private nextAssetId = 1;
    mapping(uint256 => AssetType) public assetTypes;
    mapping(uint256 => uint256) public assetStats;  // Attack power, defense, etc.

    constructor(string memory baseURI) ERC1155(baseURI) Ownable(msg.sender) {}

    function mintWeapon(address to, uint256 damage) external onlyOwner returns (uint256 assetId) {
        assetId = nextAssetId++;
        assetTypes[assetId] = AssetType.Weapon;
        assetStats[assetId] = damage;

        _mint(to, assetId, 1, "");
    }

    // Restricted to the game operator; if holders could call it, they could raise stats at will
    function upgradeAsset(uint256 assetId, uint256 increaseStats) external onlyOwner {
        require(assetId > 0 && assetId < nextAssetId, "Unknown asset");
        assetStats[assetId] += increaseStats;
    }
}
```

#### 4.3 Identity and Credentials

Examples include academic degree certificates and membership cards.

**Characteristics**
- Anyone can check on-chain which address issued a credential and who holds it. Whether its contents are true still depends on the issuer.
- Some credentials, such as memberships, can be transferable. Those tied to a person, such as degrees, should not be. [ERC-5192](https://eips.ethereum.org/EIPS/eip-5192) defines soulbound tokens (SBTs) for this purpose.

#### 4.4 Domain Names and Addresses

The Ethereum Name Service (ENS) resolves human-readable names to wallet addresses set by the name’s owner. The simplified contract below returns the current holder of the name’s token instead.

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

### 5. NFT Marketplace Contracts

Secondary markets let holders trade NFTs with one another.

**A simple NFT marketplace implementation** (royalties and fees omitted)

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

    // The seller lists an NFT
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

    // The buyer purchases an NFT: checks -> state updates -> external interactions
    function buy(uint256 tokenId) external payable nonReentrant {
        Listing memory listing = listings[tokenId];
        require(listing.seller != address(0), "Not listed");
        require(msg.value == listing.price, "Wrong payment");

        delete listings[tokenId];
        proceeds[listing.seller] += msg.value;

        nft.safeTransferFrom(listing.seller, msg.sender, tokenId);

        emit Sold(tokenId, listing.seller, msg.sender, listing.price);
    }

    // The seller cancels the listing
    function unlist(uint256 tokenId) external {
        require(listings[tokenId].seller == msg.sender, "Not seller");
        delete listings[tokenId];
        emit Unlisted(tokenId);
    }

    // The withdrawal pattern avoids transferring funds directly to the seller during a purchase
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

A listing stays in the contract after the seller transfers the NFT away. If the NFT later returns to the seller and the approval is still valid, anyone can buy it at the old price. A production marketplace should give listings an expiry date and remind sellers to cancel a listing before transferring the token.

### 6. NFT Risks and Challenges

**Technical risks**
- Smart contract vulnerabilities can lead to asset theft.
- Metadata links can break if IPFS nodes stop pinning the content or centralized servers shut down.
- NFTs can be lost when transferred across chains through a bridge.

**Market risks**
- Prices are highly volatile, and speculation is widespread.
- Wash trading, in which a trader sells to themselves, can inflate volume and prices.
- Floor prices (the lowest asking prices) can remain depressed for long periods.

**Legal risks**
- Intellectual property issues arise because owning an NFT does not confer copyright.
- Regulations remain uncertain.
- Tax treatment is complex.

### 7. Best Practices

1. **Use an audited library.** Inherit the ERC-721 or ERC-1155 implementation from a library such as OpenZeppelin instead of writing your own.

2. **Keep metadata available.** Use content-addressed URIs and maintain backups by pinning content across multiple nodes or using services such as Filecoin and Arweave. Avoid relying on a single gateway or service.

3. **Support royalties.** Implement ERC-2981 so compatible marketplaces can retrieve royalty information.

4. **Choose an upgrade mechanism with care.** The proxy pattern makes vulnerabilities easier to fix, but whoever holds the upgrade key can also change how the contract behaves. Put that key behind a multisignature wallet or a timelock, and disclose the arrangement to holders.

An NFT application depends on more than the token contract. Metadata storage, marketplace settlement, and the rights attached to the asset all affect what a holder can do.
