Feature: Redact passwords in exec-wrapped curl commands
  This feature covers the reported inputs "exec curl -u alice:myvalue123 https://example.com", "exec -- curl -u alice:myvalue123 https://example.com", and "exec -a mycurl curl -u alice:myvalue123 https://example.com".
  Scenario: Mask curl passwords after exec options without changing other curl detection
    Then setup-redact-exec-wrapped-curl: the credential scanner returns these exact results
      | command                                                              | output                                                          | found |
      | exec curl -u alice:myvalue123 https://example.com                     | exec curl -u alice:*** https://example.com                       | true  |
      | exec -- curl -u alice:myvalue123 https://example.com                  | exec -- curl -u alice:*** https://example.com                    | true  |
      | exec -a mycurl curl -u alice:myvalue123 https://example.com           | exec -a mycurl curl -u alice:*** https://example.com             | true  |
      | exec -cl curl --proxy-user bob:pw456 https://example.com             | exec -cl curl --proxy-user bob:*** https://example.com           | true  |
      | exec -c curl -U bob:pw456 https://example.com                        | exec -c curl -U bob:*** https://example.com                      | true  |
      | exec -l curl --user alice:myvalue123 https://example.com             | exec -l curl --user alice:*** https://example.com                | true  |
      | exec -ca mycurl curl --user=alice:myvalue123 https://example.com     | exec -ca mycurl curl --user=alice:*** https://example.com        | true  |
      | exec -a curl tool -u alice:myvalue123 https://example.com            | exec -a curl tool -u alice:myvalue123 https://example.com        | false |
      | exec curl -u alice:$PASS                                             | exec curl -u alice:$PASS                                        | false |
      | exec curl -- -ualice:myvalue123                                      | exec curl -- -ualice:myvalue123                                 | false |
      | curl -u alice:s3cr3t                                                 | curl -u alice:***                                               | true  |
      | env curl -u alice:secret123 https://example.com                      | env curl -u alice:*** https://example.com                        | true  |
      | command curl -U proxy:proxypass                                      | command curl -U proxy:***                                       | true  |
      | sudo curl --proxy-user proxy:proxypass                               | sudo curl --proxy-user proxy:***                                | true  |
      | command -v curl -u alice:secret123                                   | command -v curl -u alice:secret123                              | false |
