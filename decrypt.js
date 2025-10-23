import  crypto  from 'crypto';

const key = "c25coWBm8Z8c/3v70z3QTLTW3tkoPmv4AOFQoYlWxEXhO3pv5EJDAg=="
const salt = "VUOh4rfX0VWzMusS7o+fGp/dXz9Xkaw39hfSb/BilaNUuTVFJYU/Ou/yWN/ysD4G"
const iterationsStr = "@"
const iterationsNum = "54"
const UUID = "ac42f242-34f9-45ec-a3a0-66cedcf4bfb7"
const payload = "YOUR LARGE PAYLOAD BASE64 ENCODED STRING"

function HTEjSQ(po46Xz) {
    return Uint8Array["from"](atob(po46Xz), (...po46Xz) => {
        po46Xz.length = 0x1;
        return po46Xz[0x0]["charCodeAt"](0x0);
    });
}

function opj4hsT(...br6_Vtp) {
    return br6_Vtp[0x0]["charCodeAt"](0x0) - Number(iterationsNum);
}

let iterations = opj4hsT(iterationsStr)

// get key
let ik = await crypto.subtle.importKey("raw", HTEjSQ(key), "PBKDF2", false, ["deriveKey"])

let PBKDF2Key = await crypto.subtle.deriveKey({
    ["name"]: "PBKDF2",
    ["salt"]: HTEjSQ(salt),
    ["iterations"]: iterations,
    ["hash"]: "SHA-256"
}, ik, {
    ["name"]: "AES-GCM",
    ["length"]: 256
}, true, ["encrypt"])

let exportedKey = new Uint8Array(await crypto.subtle.exportKey("raw", PBKDF2Key))
let keyBytes = new Uint8Array(exportedKey)
let finalKeyBytes = new Uint8Array(keyBytes.length + UUID.length)
finalKeyBytes.set(keyBytes)
finalKeyBytes.set(new TextEncoder().encode(UUID), keyBytes.length)
let keySHA256 = await crypto.subtle.digest("SHA-256", finalKeyBytes)
keySHA256 = new Uint8Array(keySHA256)
const finalKey = await crypto.subtle.importKey("raw", keySHA256, { name: "AES-GCM" }, false, ["decrypt"])

let payloadDecoded = new Uint8Array(Buffer.from(payload, "base64"))

const iv = payloadDecoded.slice(0, 12)
const payloadDecrypted = await crypto.subtle.decrypt({name: "AES-GCM", iv: iv }, finalKey, payloadDecoded.slice(12))

console.log(new TextDecoder().decode(new Uint8Array(payloadDecrypted)))