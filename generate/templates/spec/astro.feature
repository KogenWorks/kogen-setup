Feature: Home page
  Scenario: Astro builds the starter home page
    When the site is built
    Then index.html is emitted with the starter Astro markup
