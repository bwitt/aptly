import os
import time

from api_lib import APITest
from lib import BaseTest
from testout import TestOut

try:
    import requests
except ImportError:
    requests = None


class PprofDisabledAPITest(APITest):
    """
    GET /api/debug/pprof/ without enablePprofEndpoint
    """

    def check(self):
        self.check_equal(self.get("/api/debug/pprof/").status_code, 404)
        self.check_equal(self.get("/api/debug/pprof/cmdline").status_code, 404)


class PprofEnabledAPITest(BaseTest):
    """
    GET /api/debug/pprof/ with enablePprofEndpoint
    """
    aptly_server = None
    aptly_out = None
    debugOutput = True
    base_url = "127.0.0.1:8766"
    configOverride = {"enablePprofEndpoint": True}

    def fixture_available(self):
        return super().fixture_available() and requests is not None

    def prepare(self):
        super().prepare()

        self.aptly_out = TestOut()
        config_path = os.path.join(os.environ["HOME"], self.aptlyConfigFile)
        self.aptly_server = self._start_process(f"aptly api serve -no-lock -config={config_path} -listen={self.base_url}",
                                                stdout=self.aptly_out, stderr=self.aptly_out)
        time.sleep(1)

    def run(self):
        pass

    def debug_output(self):
        return self.aptly_out.get_contents()

    def shutdown(self):
        if self.aptly_server is not None:
            self.aptly_server.terminate()
            self.aptly_server.wait()
            self.aptly_server = None
        if self.aptly_out is not None:
            self.aptly_out.close()
            self.aptly_out = None
        super().shutdown()

    def check(self):
        resp = requests.get(f"http://{self.base_url}/api/debug/pprof/")
        self.check_equal(resp.status_code, 200)
        self.check_in("goroutine", resp.text)

        resp = requests.get(f"http://{self.base_url}/api/debug/pprof/cmdline")
        self.check_equal(resp.status_code, 200)
        self.check_in(f"-listen={self.base_url}", resp.text)
