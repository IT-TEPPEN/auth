// The fingerprint ssh-keygen -l shows (SHA256:...) of a public key kept as "type base64"; null if it
// is not one.
export async function sshFingerprint(publicKey: string): Promise<string | null> {
  const [, base64] = publicKey.split(" ");
  if (!base64) return null;
  let blob: Uint8Array<ArrayBuffer>;
  try {
    blob = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
  } catch {
    return null;
  }
  const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", blob));
  return `SHA256:${btoa(String.fromCharCode(...digest)).replace(/=+$/, "")}`;
}
