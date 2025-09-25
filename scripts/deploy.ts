import { ethers } from "hardhat";

async function main() {
  const Token = await ethers.getContractFactory("Mint");
  const token = await Token.deploy("TakagiCoin", "TKG");
  await token.waitForDeployment();
  const addr = await token.getAddress();

  console.log("TOKEN_ADDRESS:", addr);
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});