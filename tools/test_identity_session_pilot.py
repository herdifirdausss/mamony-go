"""Cover the pilot's exact-test verdict guard with synthetic Go test events."""

import json
import unittest

from postgrestest.identity_session_pilot import BROWSER_PACKAGE, SESSION_TEST, exact_session_pass


class SessionEvidenceTest(unittest.TestCase):
    def test_only_the_named_test_in_the_browser_package_proves_success(self):
        for action, package, test, expected in [
            ("pass", BROWSER_PACKAGE, SESSION_TEST, True),
            ("pass", BROWSER_PACKAGE, None, False),
            ("pass", BROWSER_PACKAGE, SESSION_TEST + "Other", False),
            ("pass", BROWSER_PACKAGE + "/other", SESSION_TEST, False),
            ("skip", BROWSER_PACKAGE, SESSION_TEST, False),
            ("fail", BROWSER_PACKAGE, SESSION_TEST, False),
        ]:
            with self.subTest(action=action, package=package, test=test):
                event = {"Action": action, "Package": package, "Test": test}
                package_pass = {"Action": "pass", "Package": BROWSER_PACKAGE}
                self.assertEqual(
                    exact_session_pass(json.dumps(event) + "\n" + json.dumps(package_pass)),
                    expected,
                )
