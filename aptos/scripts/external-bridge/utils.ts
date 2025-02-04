export function getUsdcConfig(net: string) {
  switch (net) {
    case "testnet":
      return {
        iris_api: "https://iris-api-sandbox.circle.com",
        message_transmitter:
          "0x81e86cebf457a0c6004f35bd648a2794698f52e0dde09a48619dcd3d4cc23d9",
        token_messenger_minter:
          "0x5f9b937419dda90aa06c1836b7847f65bbbe3f1217567758dc2488be31a477b9",
        stablecoin:
          "0x72d1e6aa6a648a3afc5d45d8d66b353f1e1837a728c0813beec77f28a697fa7a",
        usdc: "0x69091fbab5f7d635ee7ac5098cf0c1efbe31d68fec0f2cd565e8d168daf52832",
        aptos_extensions:
          "0xb75a74c6f8fddb93fdc00194e2295d8d5c3f6a721e79a2b86884394dcc554f8f",
        domainId: 9,
      };
    case "mainnet":
      return {
        iris_api: "https://iris-api.circle.com",
        usdc: "",
        stableCoin: "",
        message_transmitter_id: "",
        message_transmitter_state: "",
        token_messenger_minter_id: "",
        token_messenger_minter_state: "",
        domainId: 9,
        treasury: "",
      };
  }
  throw "wrong net";
}

export async function fetchMessageAndAssettation(
  net: string,
  txHash: string,
  domainId: number
): Promise<any> {
  let attestationResponse: any = {};
  while (
    attestationResponse.error ||
    !attestationResponse.messages ||
    attestationResponse.messages?.[0]?.attestation === "PENDING"
  ) {
    const response = await fetch(
      `${getUsdcConfig(net).iris_api}/messages/${domainId}/${txHash}`
    );
    attestationResponse = await response.json();
    if (
      attestationResponse.error ||
      !attestationResponse.messages ||
      attestationResponse.messages?.[0]?.attestation === "PENDING"
    ) {
      await new Promise((r) => setTimeout(r, 2000));
    }
  }
  return attestationResponse.messages[0];
}
