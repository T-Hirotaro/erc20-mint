import { ethers } from "hardhat";

async function main() {
    const tokenAddress : string = process.env.TOKEN_ADDRESS as string;
    const to : string = process.argv[2];
    const amt: string = process.argv[3];

    const token = await ethers.getContractAt("Mint", tokenAddress);
    const amount = ethers.parseEther(amt);

    const tx = await token.mint(to, amount);
    console.log(tx);
    await tx.wait();
}

main().catch((error) => {
    console.error(error);
    process.exitCode = 1;
});