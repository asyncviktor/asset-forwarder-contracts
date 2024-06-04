import { task } from "hardhat/config";
import { TaskArguments } from "hardhat/types";
import fs from "fs";
import _ from "lodash";
import { validateInput } from "./validateInput";
const MINTER_ROLE = "0x9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a6";

//TODO: take inputs from task as params
task("deploy:UpgradeableERC20")
    .setAction(async function (_taskArguments: TaskArguments, hre) {
        const network = hre.hardhatArguments.network;
        if (network == undefined) {
            return;
        }
        const chainId = hre.network.config.chainId;
        if (chainId == undefined) {
            return;
        }

        const _name = "Test Route";
        const _symbol = "TEST ROUTE";
        const _decimal = 18;
        const [deployer] = await hre.ethers.getSigners();
        console.log("deployer.address ->", deployer.address);
        console.log("InitParams", _name, _symbol, _decimal);
        await validateInput();

        console.log("Deployment Started");
        const Token = await hre.ethers.getContractFactory("UpgradeableERC20");
        const TokenProxy = await hre.upgrades.deployProxy(
            // @ts-ignore
            Token,
            [_name, _symbol, _decimal],
            {
                kind: "uups",
                txOverrides: { 
                    // gasPrice: 0,
                    gasLimit: 6000000 
                }
            }
        );
        const txn = await TokenProxy.waitForDeployment();
        const tokenAddress = await TokenProxy.getAddress();
        console.log("TokenUpgradeable Proxy Contract deployed to: ", tokenAddress);

        const deployTx = TokenProxy.deploymentTransaction();
        console.log(tokenAddress + "-" + deployTx?.blockNumber);
        const implementationAddr = await hre.upgrades.erc1967.getImplementationAddress(tokenAddress);
        console.log("TokenUpgradeable Implementation Contract deployed to: ", implementationAddr);
        
        console.log("Deployment Storage Ended ");

        if (tokenAddress) {
            const implContract = await hre.upgrades.erc1967.getImplementationAddress(tokenAddress);
            await hre.run("verify:verify", {
                address: implContract
            });
        }
        //DO NOT REMOVE this log, required for devops automation
        else console.log("");
    });
