Feature: Redact user passwords for path-qualified curl

  Scenario: Match curl by executable basename
    Then setup-redact-path-curl-user: the credential scanner returns these exact results
      | command                                                   | output                                                | found |
      | /usr/bin/curl -u alice:s3cr3t https://example.com          | /usr/bin/curl -u alice:*** https://example.com         | true  |
      | /usr/bin/curl --proxy-user bob:p4ss https://example.com    | /usr/bin/curl --proxy-user bob:*** https://example.com | true  |
      | /opt/bin/curl -U alice:s3cr3t                              | /opt/bin/curl -U alice:***                             | true  |
      | /opt/bin/curl --user alice:pass                            | /opt/bin/curl --user alice:***                         | true  |
      | /opt/bin/curl -ualice:s3cr3t                               | /opt/bin/curl -ualice:***                              | true  |
      | /opt/bin/curl -Ualice:pass                                 | /opt/bin/curl -Ualice:***                              | true  |
      | /opt/bin/curl --user=alice:s3cr3t                           | /opt/bin/curl --user=alice:***                         | true  |
      | /opt/bin/curl --proxy-user=alice:pass                       | /opt/bin/curl --proxy-user=alice:***                   | true  |
      | mycurl -u alice:s3cr3t                                    | mycurl -u alice:s3cr3t                                | false |
      | /usr/bin/mycurl -u alice:s3cr3t                           | /usr/bin/mycurl -u alice:s3cr3t                        | false |
