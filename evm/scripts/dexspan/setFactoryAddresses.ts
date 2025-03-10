import Web3 from "web3";
import fs from "fs-extra";

async function createMultiCallData(web3: any, data: string[]) {
    const dataRaw = web3.eth.abi.encodeFunctionCall(
        {
            "inputs": [
                {
                    "internalType": "bytes[]",
                    "name": "data",
                    "type": "bytes[]"
                }
            ],
            "name": "multicall",
            "outputs": [
                {
                    "internalType": "bytes[]",
                    "name": "results",
                    "type": "bytes[]"
                }
            ],
            "stateMutability": "nonpayable",
            "type": "function"
        },
        [ 
            data
        ]
    );

    return dataRaw;
}

async function createFactoryAddressCallData(web3: any, flagCode: number, factoryAddress: string) {
    const dataRaw = web3.eth.abi.encodeFunctionCall(
        {
            "inputs": [
                {
                    "internalType": "uint256",
                    "name": "_flagCode",
                    "type": "uint256"
                },
                {
                    "internalType": "address",
                    "name": "_factoryAddress",
                    "type": "address"
                }
            ],
            "name": "setFlagToFactoryAddress",
            "outputs": [],
            "stateMutability": "nonpayable",
            "type": "function"
        },
        [ 
            flagCode,
            factoryAddress
        ]
      );

      return dataRaw;
}

async function main() {
    const chainId = 1; // change chain Id here
    const web3 = new Web3(new Web3.providers.HttpProvider("https://rpc.ankr.com/polygon_mumbai"));

    const factories: any[] = await fs.readJSON("./scripts/addresses.json")

    const factoryAddresses = factories.filter(e => e?.chainId == chainId)[0]?.addresses;

    if (factoryAddresses == null) console.error("cant fetch factory addr");

    const factoryAddressCallData = [];

    for (let index=0; index <factoryAddresses.length; index++) {
        const callData = await createFactoryAddressCallData(web3, factoryAddresses[index].flag, factoryAddresses[index].address);
        if (callData == null) throw new Error(`error in creating calldata`);

        //console.log(callData)

        factoryAddressCallData.push(callData);   
    }

    const ans = await createMultiCallData(web3, factoryAddressCallData);

    console.log(`CHAIN ${chainId}`)
    console.log(ans);
}

main();
