Feature: Distributed file system (master/worker)
  As a DFS client
  I want to upload and download files through the master
  So that file identity survives storage on workers

  Scenario: Same-length files keep distinct identities
    Given a running worker and master
    When I upload "AAAA" as a.txt and "BBBB" as b.txt
    Then both downloads return their original bytes
    And listing shows both files

  Scenario: Unknown file id fails cleanly
    Given a running master
    When I download an id that was never uploaded
    Then I receive a file-not-found error
