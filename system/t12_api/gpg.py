import inspect
import os
import subprocess
import tempfile
import json

from api_lib import APITest


def check_gpgkey_exists(gpg_key, keyring):
    p = subprocess.Popen([
        "gpg", "--no-default-keyring",
        "--keyring", keyring,
        "--fingerprint", gpg_key],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    p.communicate()
    if p.returncode != 0:
        raise Exception("gpg key does not exists")


class GPGAPITestAddKey(APITest):
    """
    POST /gpg/key
    """
    requiresGPG2 = True

    fixtureCmds = [
        "gpgconf --kill dirmngr",
        "gpgconf --launch dirmngr",
        "sleep 2"
    ]

    def check(self):
        with tempfile.NamedTemporaryFile(suffix=".pub") as keyring:
            gpgkeyid = "9E3E53F19C7DE460"
            resp = self.post("/api/gpg/key", json={
                "Keyserver": "hkp://keyserver.ubuntu.com:80",
                "Keyring": keyring.name,
                "GpgKeyID": gpgkeyid
            })
            if resp.status_code != 200:
                output = json.loads(resp.text)
                print(f"{output}\n")
            self.check_equal(resp.status_code, 200)
            check_gpgkey_exists(gpgkeyid, keyring.name)


class GPGAPITestAddKeyArmor(APITest):
    """
    POST /gpg/key
    """
    def check(self):
        keyfile = os.path.join(os.path.dirname(inspect.getsourcefile(APITest)),
                               "files") + "/launchpad.key"
        gpgkeyid = "3B1F56C0"

        with open(keyfile, 'r') as keyf:
            gpgkeyarmor = keyf.read()

        with tempfile.NamedTemporaryFile(suffix=".pub") as keyring:
            resp = self.post("/api/gpg/key", json={
                "Keyring": keyring.name,
                "GpgKeyArmor": gpgkeyarmor
            })

            self.check_equal(resp.status_code, 200)
            check_gpgkey_exists(gpgkeyid, keyring.name)


class GPGAPITestListDeleteKey(APITest):
    """
    GET /gpg/keys, DELETE /gpg/key
    """
    def list_keys(self, keyring):
        resp = self.get("/api/gpg/keys", params={"keyring": keyring})
        self.check_equal(resp.status_code, 200)
        return sorted((key["KeyID"], key["UserIDs"]) for key in resp.json()["Keys"])

    def check(self):
        files = os.path.join(os.path.dirname(inspect.getsourcefile(APITest)), "files")
        # keyring name relative to ~/.gnupg, like the default trustedkeys.gpg
        keyring = "aptlytest-" + self.random_name() + ".gpg"
        keyring_path = os.path.join(os.environ["HOME"], ".gnupg", keyring)

        launchpad = ("A5279A973B1F56C0", ["Launchpad sim"])
        flat = ("DC78B2DDEABC47B7", ["Johannes Ranke <johannes.ranke@jrwb.de>"])

        try:
            for keyfile in ("launchpad.key", "flat.key"):
                with open(os.path.join(files, keyfile), 'r') as keyf:
                    resp = self.post("/api/gpg/key", json={
                        "Keyring": keyring,
                        "GpgKeyArmor": keyf.read()
                    })
                self.check_equal(resp.status_code, 200)

            self.check_equal(self.list_keys(keyring), [launchpad, flat])

            resp = self.delete("/api/gpg/key", json={"Keyring": keyring,
                                                     "GpgKeyID": "02219381E9161C78A46CB2BFA5279A973B1F56C0"})
            self.check_equal(resp.status_code, 200)
            self.check_equal(self.list_keys(keyring), [flat])

            # key is not in the keyring anymore
            resp = self.delete("/api/gpg/key", json={"Keyring": keyring, "GpgKeyID": "A5279A973B1F56C0"})
            self.check_equal(resp.status_code, 400)
            self.check_in("not found", resp.json()["error"])

            resp = self.delete("/api/gpg/key", json={"Keyring": keyring})
            self.check_equal(resp.status_code, 400)
            self.check_equal(resp.json(), {"error": "GpgKeyID is required"})

            self.check_equal(self.list_keys(keyring), [flat])
        finally:
            for path in (keyring_path, keyring_path + "~"):
                if os.path.exists(path):
                    os.remove(path)
