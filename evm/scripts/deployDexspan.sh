#!/bin/bash

# Check if the necessary parameters are provided
if [ "$#" -ne 1 ]; then
    echo "Usage: ./deploy_all_networks.sh PRIVATE_KEY"
    exit 1
fi

# Assigning variables
PRIVATE_KEY=$1

# Contract details
CONTRACT_PATH="contracts/dexspan/DexSpan.sol:DexSpan"

# Define an associative array for each network with details like RPC URL, Etherscan API key, and constructor arguments
# declare -A NETWORKS=(
#     ["NETWORK_1"]= ["RPC_URL"]="https://rpc.ankr.com/polygon_mumbai" ["ETHERSCAN_API_KEY"]="43A14UI3HB6DHBGGE3JRSZB4J9V3P1S9SE" ["CONSTRUCTOR_ARGS"]="0x5b7BA3825Aa75dFf02C3e6fD26db0170402DB299" "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE" "0x9c3C9283D3e44854697Cd22D3Faa240Cfb032889"
#     ["NETWORK_2"]=["RPC_URL"]="https://rpc.ankr.com/eth_goerli" ["ETHERSCAN_API_KEY"]="FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ" ["CONSTRUCTOR_ARGS"]="0x029c3aD469F9741B8ccbEC16CF155677F7d3cbaB" "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE" "0xb4fbf271143f4fbf7b91a5ded31805e42b2208d6"
#     ["NETWORK_3"]= ["RPC_URL"]="https://api.avax-test.network/ext/bc/C/rpc" ["ETHERSCAN_API_KEY"]="85ZAT7D7WMXGGS5YKITCQ7YA9GU1G6R68B" ["CONSTRUCTOR_ARGS"]="0x8A63836e2834A47C57e9AFD1157425649cb73209" "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE" "0xd00ae08403B9bbb9124bB305C09058E32C39A48c" 
# )

# NETWORKS=(
#     ["https://rpc.ankr.com/polygon_mumbai"]="43A14UI3HB6DHBGGE3JRSZB4J9V3P1S9SE 0x5b7BA3825Aa75dFf02C3e6fD26db0170402DB299 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0x9c3C9283D3e44854697Cd22D3Faa240Cfb032889"
#     # ["https://rpc.ankr.com/NETWORK_2"]="API_KEY_2 ARGS_2"
#     # ["https://rpc.ankr.com/NETWORK_3"]="API_KEY_3 ARGS_3"
# )




# # Loop over each network and deploy the contract
# for RPC_URL in "${!NETWORKS[@]}"
# do
#    NETWORK_DETAILS=(${NETWORKS[$RPC_URL]})
#    ETHERSCAN_API_KEY="${NETWORK_DETAILS[0]}"
#    CONSTRUCTOR_ARGS="${NETWORK_DETAILS[@]:1}"
   
#    forge create --rpc-url "$RPC_URL" --private-key "$PRIVATE_KEY" "$CONTRACT_PATH" --constructor-args "$CONSTRUCTOR_ARGS" --etherscan-api-key "$ETHERSCAN_API_KEY" --verify

#    # Check the exit status of the command
#    if [ "$?" -eq 0 ]; then
#        echo "Contract deployment to $RPC_URL was successful!"
#    else
#        echo "An error occurred during contract deployment to $RPC_URL."
#        exit 1
#    fi
# done


NETWORKS=(
    # [NETWORK_1]="https://rpc.ankr.com/polygon_mumbai 43A14UI3HB6DHBGGE3JRSZB4J9V3P1S9SE 0x9a25fb4d3ddada4ca9ad8bdff6fa63757a9fe55a 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0x9c3C9283D3e44854697Cd22D3Faa240Cfb032889 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
    # [NETWORK_1]="https://api.avax-test.network/ext/bc/C/rpc 85ZAT7D7WMXGGS5YKITCQ7YA9GU1G6R68B 0x2dc0cc49904efe8744c103269269610739b72df3 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0xd00ae08403B9bbb9124bB305C09058E32C39A48c 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
    [NETWORK_1]="https://rpc.ankr.com/eth_goerli FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ 0x925bfc688d003023a12149c32b040a411f1ae1d1 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0xb4fbf271143f4fbf7b91a5ded31805e42b2208d6 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"

    # [NETWORK_1]="https://rpc.ankr.com/polygon_mumbai 43A14UI3HB6DHBGGE3JRSZB4J9V3P1S9SE 0x5b7BA3825Aa75dFf02C3e6fD26db0170402DB299 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0x9c3C9283D3e44854697Cd22D3Faa240Cfb032889 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
    # [NETWORK_1]="https://polygon-rpc.com 6E5MNHTE8UGANASHSZSIRZPBRKAE9H4775 0x260687ebc6c55dadd578264260f9f6e968f7b2a5 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0x0d500B1d8E8eF31E21C99d1Db9A6444d3ADf1270 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
    # [NETWORK_1]="https://avalanche.public-rpc.com QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI 0x21c1e74caadf990e237920d5515955a024031109 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
    # [NETWORK_1]="https://arb1.arbitrum.io/rpc PYS4PX4TM67DRG82ZJQPDSZPEJYYCB6ZE5 0x21c1e74caadf990e237920d5515955a024031109 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0x82aF49447D8a07e3bd95BD0d56f35241523fBab1 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
    # [NETWORK_2]="https://rpc.ankr.com/eth_goerli FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ 0x029c3aD469F9741B8ccbEC16CF155677F7d3cbaB 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0xb4fbf271143f4fbf7b91a5ded31805e42b2208d6 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
    # [NETWORK_3]="https://api.avax-test.network/ext/bc/C/rpc 85ZAT7D7WMXGGS5YKITCQ7YA9GU1G6R68B 0x8A63836e2834A47C57e9AFD1157425649cb73209 0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE 0xd00ae08403B9bbb9124bB305C09058E32C39A48c 0xb599a1e294Ec6608d68987fC9A2d4d155eEd9160"
)

# Loop over each network to deploy the contract
for NETWORK in "${!NETWORKS[@]}"
do
   # Reading the details into an array
   read -r -a DETAILS <<< "${NETWORKS[$NETWORK]}"
   
   # Extracting details
   RPC_URL="${DETAILS[0]}"
   ETHERSCAN_API_KEY="${DETAILS[1]}"
   ASSET_FORWARDER="${DETAILS[2]}"
   NATIVE="${DETAILS[3]}"
   WNATIVE="${DETAILS[4]}"
   SKIM="${DETAILS[5]}"
   
   # Command to deploy the contract
   forge create --rpc-url "$RPC_URL" --private-key "$PRIVATE_KEY" "$CONTRACT_PATH" --constructor-args "$ASSET_FORWARDER" "$NATIVE" "$WNATIVE" "$SKIM" --etherscan-api-key "$ETHERSCAN_API_KEY" --verify 
   if [ "$?" -eq 0 ]; then
    echo "Contract deployment was successful!"
else
    echo "An error occurred during contract deployment."
    exit 1
   # Output the result of the deployment command
#    echo "Deployment on $NETWORK completed with exit code $?"
fi
done