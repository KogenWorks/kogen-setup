Feature: Detect credential URLs with an empty username

  Scenario: Redact a Redis URL password with no username
    Then setup-cred-empty-username-url: scanning the command returns the specified text and detection flag
      """
      initCredentialLiteral("redis-cli -u redis://:s3cr3tPass@localhost:6379 PING")
      ("redis-cli -u redis://:***@localhost:6379 PING", true)
      """

  Scenario: Redact an HTTPS URL password with no username
    Then setup-cred-empty-username-url: scanning the command returns the specified text and detection flag
      """
      initCredentialLiteral("curl https://:tok123@example.com/api")
      ("curl https://:***@example.com/api", true)
      """

  Scenario: Leave a URL environment reference alone
    Then setup-cred-empty-username-url: scanning the command returns the specified text and detection flag
      """
      initCredentialLiteral("redis-cli -u redis://:$REDIS_PASS@localhost:6379 PING")
      ("redis-cli -u redis://:$REDIS_PASS@localhost:6379 PING", false)
      """
