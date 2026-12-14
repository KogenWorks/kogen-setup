Feature: Redact passwords in wrapped curl commands

  Scenario: Recognize the wrapped executable and mask only literal passwords
    Then setup-redact-wrapped-curl-credentials: the credential scanner returns these exact results
      | command                                                              | output                                                               | found |
      | env curl -u alice:secret123 https://example.com                       | env curl -u alice:*** https://example.com                             | true  |
      | env FOO=bar /usr/bin/curl --user alice:secret123 https://example.com   | env FOO=bar /usr/bin/curl --user alice:*** https://example.com         | true  |
      | command curl -U proxy:proxypass https://example.com                   | command curl -U proxy:*** https://example.com                         | true  |
      | sudo curl --proxy-user proxy:proxypass https://example.com            | sudo curl --proxy-user proxy:*** https://example.com                   | true  |
      | /usr/bin/env -i -u FOO -- FOO=bar /usr/bin/curl -ualice:secret123      | /usr/bin/env -i -u FOO -- FOO=bar /usr/bin/curl -ualice:***             | true  |
      | command -p -- /usr/bin/curl -Uproxy:proxypass                         | command -p -- /usr/bin/curl -Uproxy:***                               | true  |
      | /usr/bin/sudo -n -u alice -- curl --user="alice:secret123"            | /usr/bin/sudo -n -u alice -- curl --user="alice:***"                  | true  |
      | sudo --user=alice /usr/bin/curl --proxy-user=proxy:proxypass           | sudo --user=alice /usr/bin/curl --proxy-user=proxy:***                  | true  |
      | env curl -u alice:$PASS                                               | env curl -u alice:$PASS                                               | false |
      | env FOO=bar /usr/bin/curl --user "alice:${PASS}"                       | env FOO=bar /usr/bin/curl --user "alice:${PASS}"                       | false |
      | command -p curl -Uproxy:$PASS                                         | command -p curl -Uproxy:$PASS                                         | false |
      | sudo -n curl --proxy-user=proxy:${PASS}                               | sudo -n curl --proxy-user=proxy:${PASS}                               | false |
      | env curl -- -ualice:secret123                                         | env curl -- -ualice:secret123                                         | false |
      | env -u curl tool -U proxy:proxypass                                   | env -u curl tool -U proxy:proxypass                                   | false |
      | command echo curl -u alice:secret123                                 | command echo curl -u alice:secret123                                 | false |
      | sudo -u curl tool -u alice:secret123                                   | sudo -u curl tool -u alice:secret123                                   | false |
      | command -v curl -u alice:secret123                                    | command -v curl -u alice:secret123                                    | false |
      | env curl -u alice:secret123; tool -u alice:secret123                  | env curl -u alice:***; tool -u alice:secret123                        | true  |
      | /usr/bin/curl -u alice:secret123                                      | /usr/bin/curl -u alice:***                                            | true  |
