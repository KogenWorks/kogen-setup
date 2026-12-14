Feature: Redact passwords in bundled curl user options
  This feature checks command text without executing it.

  Scenario: Mask only literal curl auth passwords before end of options
    Then setup-redact-curl-bundled-user-flags: the credential scanner returns these exact results
      | command | output | found |
      | curl -u alice:topsecret | curl -u alice:*** | true |
      | curl -U proxyuser:proxypass | curl -U proxyuser:*** | true |
      | curl --user alice:topsecret | curl --user alice:*** | true |
      | curl --proxy-user proxyuser:proxypass | curl --proxy-user proxyuser:*** | true |
      | curl -ualice:topsecret | curl -ualice:*** | true |
      | curl -Uproxy:pass | curl -Uproxy:*** | true |
      | curl --user=alice:topsecret | curl --user=alice:*** | true |
      | curl --proxy-user=proxy:pass | curl --proxy-user=proxy:*** | true |
      | curl -- -su alice:topsecret -fsSLu alice:topsecret -sU proxyuser:proxypass -sualice:topsecret -sUproxy:pass | curl -- -su alice:topsecret -fsSLu alice:topsecret -sU proxyuser:proxypass -sualice:topsecret -sUproxy:pass | false |
      | curl -u alice:$PASS | curl -u alice:$PASS | false |
      | curl --proxy-user=proxy:${PASS} | curl --proxy-user=proxy:${PASS} | false |
      | curl -su alice:topsecret https://example.com | curl -su alice:*** https://example.com | true |
      | curl -fsSLu alice:topsecret https://example.com | curl -fsSLu alice:*** https://example.com | true |
      | curl -sU proxyuser:proxypass https://example.com | curl -sU proxyuser:*** https://example.com | true |
      | curl -sualice:topsecret https://example.com | curl -sualice:*** https://example.com | true |
      | curl -su alice:topsecret | curl -su alice:*** | true |
      | curl -fsSLu alice:topsecret | curl -fsSLu alice:*** | true |
      | curl -sU proxyuser:proxypass | curl -sU proxyuser:*** | true |
      | curl -sualice:topsecret | curl -sualice:*** | true |
      | curl -sUproxy:pass | curl -sUproxy:*** | true |
      | curl -su alice:$PASS | curl -su alice:$PASS | false |
      | curl -sUproxy:${PASS} | curl -sUproxy:${PASS} | false |
      | curl --url=https://example.com | curl --url=https://example.com | false |
      | curl -sHUser-Agent:plain https://example.com | curl -sHUser-Agent:plain https://example.com | false |
      | curl -suuser:password | curl -suuser:*** | true |
