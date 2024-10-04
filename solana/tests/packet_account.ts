import * as anchor from "@coral-xyz/anchor";
import { SystemProgram, PublicKey } from "@solana/web3.js";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";

const CHUNK = 800;

export const packetAccountTest = async (testClient: TestClient) => {
  it("append packet account", async () => {
    let packet = [1, 2, 3, 4];
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(Buffer.from(packet));

    const beforeAccountData = Uint8Array.from(
      (
        await testClient.provider.connection.getAccountInfo(packetAccount, {
          "commitment": "confirmed",
        })
      ).data
    );
    assert(
      beforeAccountData.slice(0, 8).toString() ==
        [119, 75, 138, 68, 18, 124, 83, 123].toString()
    );
    assert(
      new PublicKey(beforeAccountData.slice(8, 40)).toString() ==
        testClient.deployer.publicKey.toString()
    );
    assert(
      new anchor.BN(beforeAccountData.slice(41, 45).reverse()).toString() == "4"
    );
    assert(beforeAccountData.slice(45).toString() == packet.toString());

    /// now append
    packet = new Array(1234).fill(1).map(() => testClient.getRandomInt(1, 100));

    const times = Math.ceil(packet.length / CHUNK);
    for (let idx = 0; idx < times; idx++) {
      const slice = packet.slice(
        idx * CHUNK,
        Math.min((idx + 1) * CHUNK, packet.length)
      );
      await testClient.asset_forwarder_program.methods
        .appendPacketAccount(packetSeed, Buffer.from(slice))
        .accounts({
          packetAccount,
          signer: testClient.deployer.publicKey,
          systemProgram: SystemProgram.programId,
        })
        .signers([testClient.deployer])
        .rpc({
          "commitment": "confirmed",
        });
    }

    const afterAccountData = Uint8Array.from(
      (
        await testClient.provider.connection.getAccountInfo(packetAccount, {
          "commitment": "confirmed",
        })
      ).data
    );
    assert(
      afterAccountData.slice(0, 8).toString() ==
        [119, 75, 138, 68, 18, 124, 83, 123].toString()
    );
    assert(
      new PublicKey(afterAccountData.slice(8, 40)).toString() ==
        testClient.deployer.publicKey.toString()
    );
    assert(
      new anchor.BN(afterAccountData.slice(41, 45).reverse()).toString() ==
        (packet.length + 4).toString()
    );
    assert(
      afterAccountData.slice(45).toString() ==
        Uint8Array.from([...[1, 2, 3, 4], ...packet]).toString()
    );
  });

  it("update packet account", async () => {
    let packet = [1, 2, 3, 4, 4, 5, 6, 7, 7, 9, 1, 0];
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(Buffer.from(packet));

    const beforeAccountData = Uint8Array.from(
      (
        await testClient.provider.connection.getAccountInfo(packetAccount, {
          "commitment": "confirmed",
        })
      ).data
    );
    assert(
      beforeAccountData.slice(0, 8).toString() ==
        [119, 75, 138, 68, 18, 124, 83, 123].toString()
    );
    assert(
      new PublicKey(beforeAccountData.slice(8, 40)).toString() ==
        testClient.deployer.publicKey.toString()
    );
    assert(
      new anchor.BN(beforeAccountData.slice(41, 45).reverse()).toString() ==
        packet.length.toString()
    );
    assert(beforeAccountData.slice(45).toString() == packet.toString());

    const from = new anchor.BN(2);
    const to = new anchor.BN(5);
    const replaceWith = [68, 69, 70];
    await testClient.asset_forwarder_program.methods
      .updatePacketAccount(packetSeed, Buffer.from(replaceWith), from, to)
      .accounts({
        packetAccount,
        signer: testClient.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        "commitment": "confirmed",
      });

    const afterAccountData = Uint8Array.from(
      (
        await testClient.provider.connection.getAccountInfo(packetAccount, {
          "commitment": "confirmed",
        })
      ).data
    );
    assert(
      afterAccountData.slice(0, 8).toString() ==
        [119, 75, 138, 68, 18, 124, 83, 123].toString()
    );
    assert(
      new PublicKey(afterAccountData.slice(8, 40)).toString() ==
        testClient.deployer.publicKey.toString()
    );
    assert(
      new anchor.BN(afterAccountData.slice(41, 45).reverse()).toString() ==
        packet.length.toString()
    );
    assert(
      afterAccountData.slice(45).toString() ==
        Uint8Array.from([
          ...packet.slice(0, from.toNumber()),
          ...replaceWith,
          ...packet.slice(to.toNumber()),
        ]).toString()
    );
  });

  it("delete packet account", async () => {
    let packet = [1, 2, 3, 4, 4, 5, 6, 7, 7, 9, 1, 0];
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(Buffer.from(packet));
    await testClient.asset_forwarder_program.methods
      .deletePacketAccount(packetSeed)
      .accounts({
        accountManager: null,
        packetAccount,
        creator: testClient.deployer.publicKey,
        signer: testClient.deployer.publicKey,
      })
      .signers([testClient.deployer])
      .rpc({
        "commitment": "confirmed",
      });
  });
};
