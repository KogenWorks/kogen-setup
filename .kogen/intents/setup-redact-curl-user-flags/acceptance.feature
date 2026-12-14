Feature: Redact passwords in curl user options

  Scenario: Mask only literal curl passwords
    Then setup-redact-curl-user-flags: the credential scanner returns these exact results
      | command                                      | output                                   | found |
      | curl -u alice:s3cr3t                         | curl -u alice:***                        | true  |
      | curl -ualice:s3cr3t                          | curl -ualice:***                         | true  |
      | curl --user=alice:s3cr3t                     | curl --user=alice:***                    | true  |
      | curl -U alice:s3cr3t                         | curl -U alice:***                        | true  |
      | curl --proxy-user alice:s3cr3t               | curl --proxy-user alice:***              | true  |
      | curl --user alice:pass                       | curl --user alice:***                    | true  |
      | curl -ualice:pass                            | curl -ualice:***                         | true  |
      | curl -Ualice:pass                            | curl -Ualice:***                         | true  |
      | curl --user=alice:pass                       | curl --user=alice:***                    | true  |
      | curl --proxy-user=alice:pass                 | curl --proxy-user=alice:***              | true  |
      | curl --user='token:password:part' localhost  | curl --user='token:***' localhost        | true  |
      | curl -u alice:$PASS                          | curl -u alice:$PASS                      | false |
      | curl -Ualice:${PASS}                         | curl -Ualice:${PASS}                     | false |
      | curl --user="alice:${PASS}"                   | curl --user="alice:${PASS}"               | false |
      | curl --proxy-user=alice:$PASS                | curl --proxy-user=alice:$PASS            | false |
      | curl --user alice                            | curl --user alice                        | false |
      | curl --proxy-user=alice                      | curl --proxy-user=alice                  | false |
      | curl -ualice:                                | curl -ualice:                            | false |
      | tool -u alice:pass                           | tool -u alice:pass                       | false |
      | redis-cli -u redis://:s3cr3tPass@localhost:6379 PING | redis-cli -u redis://:***@localhost:6379 PING | true |
