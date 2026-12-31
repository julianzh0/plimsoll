# Test map

Every test of plimsoll, its level and the [guarantee](README.md#guarantees) or repository rule it proves, in the
format of commons' test map. `make test-map` (part of `make qa`) checks it against the tests. A test that pins no id
has `—`: plimsoll tracks no specification, so rows cite only guarantees (`G-n`) and the rules below (`R-n`).

```testmap
go unit:
go integration: integration
go e2e: e2e
go grammars: grammars
go planted: fuzzplant
runs: scan
```

## Features

- **G-1** (critical): plimsoll never changes a repository it reads.
- **G-2** (critical): no answer shows the content of a file or the value of a setting.
- **G-7** (critical): plimsoll sends no telemetry and opens no network connection.
- **G-8** (critical): the grammars plimsoll runs are given no file, network, clock or environment.

## Tests

| Test | File | Level | Requirements | Guarantees |
|---|---|---|---|---|
| `TestDetectorsAreListedInReportOrder` | `cmd/plimsoll/detectors_test.go` | unit | — | G-5 |
| `TestGuardRulesNameEachViolation` | `cmd/plimsoll/guard_test.go` | unit | R-1–R-4 | G-7 |
| `TestAProgramFileReplacedOrGoneIsNoted` | `cmd/plimsoll/program_test.go` | unit | — | G-4 |
| `TestAProgramFileThatCannotBeReadIsNotNoted` | `cmd/plimsoll/program_unix_test.go` | unit | — | G-4 |
| `TestOnlyAGoneProgramFileCountsAsChanged` | `cmd/plimsoll/program_test.go` | unit | — | G-4 |
| `TestModuleKeepsItsGuards` | `cmd/plimsoll/guard_test.go` | unit | R-1–R-4 | G-7 |
| `TestNoticesNameEveryRedistributedComponent` | `cmd/plimsoll/guard_test.go` | unit | R-5 | — |
| `TestTheSetupPageCarriesTheReadmeCommands` | `cmd/plimsoll/guard_test.go` | unit | R-6 | — |
| `TestTheGuardTableAsImportRulesFindsWhatTheGuardFinds` | `cmd/plimsoll/import_rules_test.go` | unit | R-4 | — |
| `TestE2EProgramAnswersAndEndsOnASignal` | `cmd/plimsoll/signal_e2e_test.go` | e2e | — | G-6 |
| `TestE2EAServerSaysWhenItsProgramFileChanged` | `cmd/plimsoll/run_e2e_test.go` | e2e | — | G-4 |
| `TestE2EEndOfInputEndsTheProcess` | `cmd/plimsoll/main_e2e_test.go` | e2e | — | G-6 |
| `TestE2EArgumentsOnlyPrint` | `cmd/plimsoll/main_e2e_test.go` | e2e | — | — |
| `TestE2EATerminalAsInputGetsAHintAndStillServes` | `cmd/plimsoll/main_e2e_test.go` | e2e | — | — |
| `TestModernNegotiation` | `cmd/plimsoll/protocol_test.go` | unit | — | — |
| `TestLegacyHandshake` | `cmd/plimsoll/protocol_test.go` | unit | — | — |
| `TestProtocolErrors` | `cmd/plimsoll/protocol_test.go` | unit | — | — |
| `TestIntegrationToolsAnswerForAChangedRepository` | `cmd/plimsoll/tools_integration_test.go` | integration | — | G-1 |
| `TestIntegrationRefusals` | `cmd/plimsoll/tools_integration_test.go` | integration | — | — |
| `TestIntegrationRepositoryInALanguageWithoutAnEntry` | `cmd/plimsoll/tools_integration_test.go` | integration | — | — |
| `TestIntegrationAnswersAreRepeatableAndLeaveNoTrace` | `cmd/plimsoll/tools_integration_test.go` | integration | — | G-1, G-4 |
| `TestIntegrationEveryDetectorAnswersForOneRepository` | `cmd/plimsoll/tools_integration_test.go` | integration | — | G-1, G-2, G-5 |
| `TestIntegrationFoldersAreFollowedDayByDay` | `cmd/plimsoll/growth_integration_test.go` | integration | — | G-4 |
| `TestIntegrationReportForOneFileListsEachCopiedTestItLists` | `cmd/plimsoll/tools_integration_test.go` | integration | — | — |
| `TestStatusWithMarksReadsWordForWord` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestAnswerWithoutMarksReadsWordForWord` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestReportListsEverythingInAFixedLayout` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestStandingLeavesOutASubjectShownAsAMark` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestTextIsTheSameWhenRenderedFromItsOwnJSON` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestMergeBaseAndSingularsAreSaid` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestAnAnswerShortensButNeverHides` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestTouchedItemsAreCountedInStatusAndListedInReport` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestReportOnlyMarksAreCountedInStatusAndListedInReport` | `internal/answer/assemble_test.go` | unit | — | G-5 |
| `TestStatusPrintsEachSummaryBeforeTheStandingLine` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestAStatusWithoutMarksSaysWhatItLeftToTheLinesBelow` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestWhatComesFirstUnderNotAnalysed` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestAcknowledgedStandingItemsAreListedApartAndStaleEntriesNamed` | `internal/answer/assemble_test.go` | unit | — | G-2 |
| `TestAcknowledgedItemsAreCountedInStatusAndListedInReport` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestTheHeadlineBlockNamesWorseBetterAndNotAnalysedAreasAndTheRadius` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestTheReportListsTheRadiusFilesUnderItsRowAndSplitsThoseLeftOut` | `internal/answer/assemble_test.go` | unit | — | — |
| `TestAnAnswerOfThousandsOfItemsStaysWithinWhatAClientShows` | `internal/answer/fit_test.go` | unit | — | — |
| `TestAnAnswerOfHundredsOfFoldersKeepsTheirMarksAndTheAskedFolder` | `internal/answer/fit_test.go` | unit | — | — |
| `TestItemsWithoutAPlaceAreCountedInTheirNumber` | `internal/answer/fit_test.go` | unit | — | — |
| `TestTheHeadlineCountsAreasWorseAndBetterFromDecidingKindsOnly` | `internal/answer/headline_test.go` | unit | — | — |
| `TestAnAreaWhoseDecidingRulesDidNotRunIsNotAnalysed` | `internal/answer/headline_test.go` | unit | — | — |
| `TestADeclarationChangeMovesNoAreaAndALimitChangeDoes` | `internal/answer/headline_test.go` | unit | — | — |
| `TestTheHeadlineCountsEveryFailingMark` | `internal/answer/headline_test.go` | unit | — | G-5 |
| `TestLayoutSaysWhatIsDeclaredAndWhatIsNotUsed` | `internal/answer/layout_test.go` | unit | — | — |
| `TestLayoutLinesHoldNoValueFromOutsideTheRepository` | `internal/answer/layout_test.go` | unit | — | G-2 |
| `TestAChangedProgramIsNotedBelowTheFirstLineOfEveryAnswer` | `internal/answer/layout_test.go` | unit | — | G-4 |
| `TestCompareDerivesTheChange` | `internal/answer/mark_test.go` | unit | — | — |
| `TestIDJoinsDetectorRuleAndSubject` | `internal/answer/mark_test.go` | unit | — | — |
| `TestOrderPutsNewExactAndFarthestFirstWithTwoPerDetector` | `internal/answer/mark_test.go` | unit | — | G-5 |
| `TestCountAndDecimalFormatNumbers` | `internal/answer/mark_test.go` | unit | — | — |
| `TestQuestionsAnswerWithARealDetector` | `internal/answer/questions_test.go` | unit | — | — |
| `TestQuestionsRefuseInOnePlainSentence` | `internal/answer/questions_test.go` | unit | — | — |
| `TestNoAnswerUsesForbiddenWords` | `internal/answer/questions_test.go` | unit | — | — |
| `TestSampleAnswersAreTheSameFromTheirOwnJSON` | `internal/answer/questions_test.go` | unit | — | — |
| `TestExplainAnswersForOneItem` | `internal/answer/questions_test.go` | unit | — | — |
| `TestEveryGosecExceptionCarriesAnIDAReasonAndAnExpiry` | `internal/cmd/gosec-entries/main_test.go` | unit | R-10 | — |
| `TestExplainOfALongMarkEndsWithATruncationLine` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `TestExplainRefusesAnUnknownMark` | `internal/answer/questions_test.go` | unit | — | — |
| `TestReportTakesNamedFiles` | `internal/answer/questions_test.go` | unit | — | — |
| `TestExplainSaysAnItemIsAcknowledged` | `internal/answer/questions_test.go` | unit | — | — |
| `TestABanMarkIsAcknowledgedByItsIdentifierAndOnlyCountedInStatus` | `internal/answer/questions_test.go` | unit | — | — |
| `TestStatusAndReportCarryTheBlastRadiusAndHeadlineAndExplainLeavesThemOut` | `internal/answer/questions_test.go` | unit | — | — |
| `TestTheSamplesShowEveryRuleAndChange` | `internal/answer/samples_test.go` | unit | — | — |
| `TestNoAnswerPrintsADeclaredValueOutsideItsForm` | `internal/answer/samples_test.go` | unit | — | G-2 |
| `TestNoAnswerPrintsADeclaredValueOverItsLength` | `internal/answer/samples_test.go` | unit | — | G-2 |
| `TestPairMarks` | `internal/cochange/cochange_test.go` | unit | — | — |
| `TestTopPairsAndTheirCountAreStatistics` | `internal/cochange/cochange_test.go` | unit | — | — |
| `TestHistoryWithoutAUsableCommitIsNotAnalysed` | `internal/cochange/cochange_test.go` | unit | — | — |
| `TestPairsRunWithoutALanguageEntry` | `internal/cochange/cochange_test.go` | unit | — | — |
| `TestNoPairsInsideOnePackageFolder` | `internal/cochange/cochange_test.go` | unit | — | — |
| `TestARenamedFileKeepsItsPairs` | `internal/cochange/cochange_test.go` | unit | — | — |
| `TestPairWordingStandingAndEvidence` | `internal/cochange/wording_test.go` | unit | — | — |
| `TestEveryKindOfMarkIsInExactlyOneArea` | `internal/conventions/areas_test.go` | unit | — | — |
| `TestDocumentsNameEveryMarkOfTheCode` | `internal/conventions/areas_test.go` | unit | R-7 | — |
| `TestEveryKindAFunctionTableNamesIsInItsGrammar` | `internal/conventions/functions_test.go` | unit | — | — |
| `TestAStringEndsWhereAModelOfItsCompilerEndsIt` | `internal/conventions/functions_test.go` | unit | — | — |
| `TestEveryLanguageNamesItsImportForms` | `internal/conventions/imports_test.go` | unit | — | — |
| `TestEveryEntryQueryCompiles` | `internal/conventions/imports_test.go` | unit | — | — |
| `TestNoEntryReadsAFactBothWays` | `internal/conventions/imports_test.go` | unit | — | — |
| `TestJavaScriptFilesAreReadByTheTSXGrammar` | `internal/conventions/imports_test.go` | unit | — | — |
| `TestImportFormsFindEachStatement` | `internal/conventions/imports_test.go` | unit | — | — |
| `TestComputedAndWholeFilePatterns` | `internal/conventions/imports_test.go` | unit | — | — |
| `TestHeadersAreTheSuffixesRunOnlyThroughAnInclude` | `internal/conventions/imports_test.go` | unit | — | — |
| `TestTestDefinitionMatchesOnlyStatementStarts` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestSuffixIsTheLastExtension` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestLanguageOfAPath` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestRuleNamesHowTestCodeIsRecognized` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestDefaultLimitsNameTheirSource` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestIsBinaryLooksForANulByteInTheFirstBytes` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestPlanningRuleIsPrintedFromTheData` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestOwnValuesAreBroughtToTheirForm` | `internal/conventions/rules_test.go` | unit | — | G-2 |
| `TestNoteRuleNamesHowEachWordCounts` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestNoteWordFindsWorkingNoteNames` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestPathPatternsMatchWholePathsFromTheRoot` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestPathPatternsMatchTheirOwnPaths` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestPathPatternMatchingStaysBoundedOnDeepMisses` | `internal/conventions/rules_test.go` | unit | — | — |
| `FuzzPathPattern` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestEveryLanguageNamesItsInterpretersOrWhyNone` | `internal/conventions/scripts_test.go` | unit | — | — |
| `TestAShebangNamesTheLanguageOfItsInterpreter` | `internal/conventions/scripts_test.go` | unit | — | — |
| `FuzzScriptLanguage` | `internal/conventions/scripts_test.go` | unit | — | — |
| `TestOnlyALanguageWhoseQueryCapturesTestHoldsTestCode` | `internal/conventions/rules_test.go` | unit | — | — |
| `TestExcludingNamesAFolderWithoutContentOnce` | `internal/gitrepo/excluding_internal_test.go` | unit | — | — |
| `TestExcludingStaysWithinItsBudgetAndNamesWhatWideningDrops` | `internal/gitrepo/excluding_internal_test.go` | unit | — | — |
| `TestChangesWidenThePathspecOnlyWhenTheSystemRefusesIt` | `internal/gitrepo/excluding_internal_test.go` | unit | — | — |
| `TestIntegrationTheSameCommitsGiveTheSameNames` | `internal/gitrepo/gitrepotest/repo_integration_test.go` | integration | — | — |
| `TestIntegrationFingerprintSeesContentNotTime` | `internal/gitrepo/gitrepotest/repo_integration_test.go` | integration | — | — |
| `TestIntegrationReadLeavesTheRepositoryUnchanged` | `internal/gitrepo/history_integration_test.go` | integration | — | G-1 |
| `TestIntegrationReadParsesTheHistory` | `internal/gitrepo/history_integration_test.go` | integration | — | — |
| `TestIntegrationReadIsTheSameEverywhere` | `internal/gitrepo/history_integration_test.go` | integration | — | G-4 |
| `TestIntegrationKeptHistoryEqualsAFreshRead` | `internal/gitrepo/history_integration_test.go` | integration | — | G-4 |
| `TestIntegrationAPartialCloneKeepsWhatAFreshReadReads` | `internal/gitrepo/history_integration_test.go` | integration | — | G-4 |
| `TestIntegrationADeepenedCloneReadsAsAFreshReadDoes` | `internal/gitrepo/history_integration_test.go` | integration | — | G-4 |
| `TestIntegrationADeepenedWorktreeUnderASpaceReadsAsAFreshReadDoes` | `internal/gitrepo/history_integration_test.go` | integration | — | G-4 |
| `TestIntegrationReadsAtTheSameTimeShareOneReader` | `internal/gitrepo/history_integration_test.go` | integration | — | G-4 |
| `TestIntegrationReadIgnoresCommitSignatures` | `internal/gitrepo/history_integration_test.go` | integration | — | — |
| `TestIntegrationReadFetchesNothingFromARemote` | `internal/gitrepo/history_integration_test.go` | integration | — | G-1, G-7 |
| `TestIntegrationAPartialCloneIsReadAroundItsMissingContent` | `internal/gitrepo/history_integration_test.go` | integration | — | — |
| `TestIntegrationAPartialCloneWithScatteredMissingContentLeavesNothingOutTheSystemTakes` | `internal/gitrepo/history_integration_test.go` | integration | — | — |
| `TestIntegrationAPartialCloneIsReadAroundContentOnlyAMergeBringsIn` | `internal/gitrepo/history_integration_test.go` | integration | — | — |
| `TestIntegrationAPartialCloneMissingManyFilesIsRead` | `internal/gitrepo/history_integration_test.go` | integration | — | — |
| `TestIntegrationReadFindsTheCommitGrowthIsMeasuredFrom` | `internal/gitrepo/earlier_integration_test.go` | integration | — | — |
| `TestIntegrationReadLooksForTheEarlierCommitAlongFirstParents` | `internal/gitrepo/earlier_integration_test.go` | integration | — | — |
| `TestIntegrationReadReadsOfTheEarlierCommitOnlyTheCountedFilesThatDiffer` | `internal/gitrepo/earlier_integration_test.go` | integration | — | G-1, G-2 |
| `TestIntegrationReadOfTheEarlierCommitFetchesNothing` | `internal/gitrepo/earlier_integration_test.go` | integration | — | G-1, G-7 |
| `TestAGitFailureOnTheEarlierCommitIsSaid` | `internal/gitrepo/earlier_test.go` | unit | — | — |
| `TestQuestionsAtTheSameTimeShareOneHistoryRead` | `internal/gitrepo/history_test.go` | unit | — | G-4 |
| `TestAQuestionThatReadsTheHistoryForOthersMayBeCancelled` | `internal/gitrepo/history_test.go` | unit | — | — |
| `TestAWaitingQuestionReadsAgainAfterAFailedRead` | `internal/gitrepo/history_test.go` | unit | — | — |
| `TestAWaitingQuestionMayBeCancelled` | `internal/gitrepo/history_test.go` | unit | — | — |
| `TestANewHeadReadsOnlyTheCommitsItAdds` | `internal/gitrepo/history_test.go` | unit | — | — |
| `TestTwoHeadsReadAtTheSameTimeBothStay` | `internal/gitrepo/history_test.go` | unit | — | — |
| `FuzzParseLog` | `internal/gitrepo/history_test.go` | unit | — | — |
| `FuzzKeptHistoryEqualsAFreshRead` | `internal/gitrepo/history_test.go` | unit | — | — |
| `FuzzParseTracked` | `internal/gitrepo/parse_test.go` | unit | — | — |
| `FuzzParseStatus` | `internal/gitrepo/parse_test.go` | unit | — | — |
| `FuzzParseBatch` | `internal/gitrepo/parse_test.go` | unit | — | — |
| `FuzzPathsOfObjects` | `internal/gitrepo/parse_test.go` | unit | — | — |
| `FuzzPlanted` | `internal/gitrepo/planted_fuzz_test.go` | planted | — | — |
| `TestIntegrationReadSeesTheTrackedFilesOfBothSides` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadNamesTheBasesTrackedLinks` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadLeavesOutALinkInTheWorkingTree` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadLeavesOutTheFilesOfADeletedFolder` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadLeavesOutTheFilesOfAFolderReplacedByAFile` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadFollowsARename` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadLeavesUnwantedAndBinaryContentUnread` | `internal/gitrepo/reader_integration_test.go` | integration | — | G-2 |
| `TestIntegrationReadReadsTheFilesAnEntrySelects` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadCountsAnUnmergedFileOnce` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadAcceptsAFolderInsideTheRepository` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadRefuses` | `internal/gitrepo/reader_integration_test.go` | integration | — | G-1 |
| `TestIntegrationReadWithoutABaseUsesTheDeclaredOne` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestIntegrationReadUsesTheMergeBaseOfABranchThatMovedOn` | `internal/gitrepo/reader_integration_test.go` | integration | — | — |
| `TestRefusalKeepsItsKindOnlyForGitsOwnAnswer` | `internal/gitrepo/refusal_test.go` | unit | — | — |
| `TestHotspotsRankChangesTimesLines` | `internal/hotspots/hotspots_test.go` | unit | — | — |
| `TestHistoryWithoutAUsableCommitIsNotAnalysed` | `internal/hotspots/hotspots_test.go` | unit | — | — |
| `TestHotspotsRunWithoutALanguageEntry` | `internal/hotspots/hotspots_test.go` | unit | — | — |
| `TestAddedCodeRowsGroupNamesByFileAndReason` | `internal/links/additions_test.go` | unit | — | G-2 |
| `TestFolderCycleMarksInEachLanguage` | `internal/links/folders_test.go` | unit | — | — |
| `TestFolderCyclesCountOnlyWhatTheRuleSays` | `internal/links/folders_test.go` | unit | — | — |
| `TestAnImportOfAModuleOfSeveralFoldersIsOneBetweenSiblings` | `internal/links/folders_test.go` | unit | — | — |
| `TestLinksCountImportsPerAnalysedLanguage` | `internal/links/links_test.go` | unit | — | — |
| `TestALanguageOverTheLimitIsNotAnalysed` | `internal/links/links_test.go` | unit | — | — |
| `TestADeclaredRootIsNamedAndSearched` | `internal/links/links_test.go` | unit | — | — |
| `TestALanguageWithoutItsPrefixFile` | `internal/links/links_test.go` | unit | — | G-2 |
| `TestLinksRunWithoutALanguageEntry` | `internal/links/links_test.go` | unit | — | — |
| `TestTestImportMarksInEachLanguage` | `internal/links/links_test.go` | unit | — | — |
| `TestCycleMarks` | `internal/links/links_test.go` | unit | — | — |
| `TestRingsAreNotLookedForWhereTheEntrySaysSo` | `internal/links/links_test.go` | unit | — | — |
| `TestImportersOfTheChangeCountDirectAndAtAnyDistance` | `internal/links/links_test.go` | unit | — | — |
| `TestMostImportsRanksByDistinctOwnTargets` | `internal/links/links_test.go` | unit | — | — |
| `TestNewProductFilesWithoutAnImporterAreListed` | `internal/links/links_test.go` | unit | — | — |
| `TestAShebangScriptRunsWithoutAnImporter` | `internal/links/scripts_test.go` | unit | — | — |
| `TestFolderUseInEachLanguage` | `internal/links/uses_test.go` | unit | — | — |
| `TestFolderUseCountsOnlyWhatTheListSays` | `internal/links/uses_test.go` | unit | — | G-5 |
| `TestFolderUseNamesWhereAGoProgramIsPutTogether` | `internal/links/uses_test.go` | unit | — | G-2 |
| `TestNamedFilesGetTheirImporters` | `internal/links/links_test.go` | unit | — | — |
| `TestNoLinksLineHoldsImportText` | `internal/links/links_test.go` | unit | — | G-2 |
| `TestMostDirectImportersIsOneRowPerGoPackage` | `internal/links/links_test.go` | unit | — | — |
| `TestTheRingRuleRunsWhereItsLanguagesLinksAreUsed` | `internal/links/links_test.go` | unit | — | — |
| `TestANewFileOfAnImportedPackageIsNotListedWithoutAnImporter` | `internal/links/links_test.go` | unit | — | — |
| `TestTheRadiusOfEveryKindOfChangedFileAndUser` | `internal/links/radius_rows_test.go` | unit | — | — |
| `TestTheRadiusRowSaysWhatTheNumberIs` | `internal/links/radius_rows_test.go` | unit | — | — |
| `TestTheImportersOfTheChangeInExactWords` | `internal/links/radius_rows_test.go` | unit | — | — |
| `TestTheBlastRadiusCountsTheFilesThatUseANameTheChangeAlteredOrRemoved` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheBlastRadiusCarriesNamesAndCountsWholeFilesWhereNamesCannotBeRead` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheBlastRadiusAsksTheFilesThatNeedNoImport` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheBlastRadiusIsNotAnalysedOrALowerBoundWhereChangedFilesCannotBeCounted` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheBlastRadiusListsItsFilesProductFirst` | `internal/links/radius_test.go` | unit | — | — |
| `TestAChangedFileWhoseContentIsMissingLeavesTheRadiusNotAnalysed` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheStateOfAChangedFileFollowsWhatItsDeclarationsDid` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheBlastRadiusAddsNoNameItReadFromCode` | `internal/links/radius_test.go` | unit | — | G-2 |
| `TestAModuleDeclarationAloneMakesNoImporterOrUser` | `internal/links/radius_test.go` | unit | — | — |
| `TestALargeSwiftTargetCountsTheImportersThatCallAChangedFunction` | `internal/links/radius_test.go` | unit | — | — |
| `TestAChangeWithoutCodeHasARadiusOfZero` | `internal/links/radius_test.go` | unit | — | — |
| `TestAnIncompleteZeroSaysSoAndTheRustRuleOnlyWithRust` | `internal/links/radius_test.go` | unit | — | — |
| `TestNamesOfAnyLetterReachTheirUsers` | `internal/links/radius_test.go` | unit | — | — |
| `TestAUserTheGateLeavesOutMakesALowerBound` | `internal/links/radius_test.go` | unit | — | — |
| `TestAGatedLanguageDecidesNothingAboutAUser` | `internal/links/radius_test.go` | unit | — | — |
| `TestAUserReachedAsAWholeIsNoTestOnlyUser` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheGateHoldsWhenTwoLanguagesChangeTheSameName` | `internal/links/radius_test.go` | unit | — | — |
| `TestACodeFileRenamedToAnotherSuffixIsGone` | `internal/links/radius_test.go` | unit | — | — |
| `TestAChangedFileTheRepositoryIgnoresIsNotCounted` | `internal/links/radius_test.go` | unit | — | — |
| `TestASwiftTargetsFilesAreUsersWithoutAnImport` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheStructuredRadiusHoldsTheNumbersItsRowsSay` | `internal/links/radius_test.go` | unit | — | — |
| `TestADeletedFileWithABrokenDeclarationCountsAsAWhole` | `internal/links/radius_test.go` | unit | — | — |
| `TestAChangedFileThatCouldNotBeReadIsNotCountedAndLowersTheBound` | `internal/links/radius_test.go` | unit | — | — |
| `TestAnUntouchedFileThatCouldNotBeReadLowersTheBound` | `internal/links/radius_test.go` | unit | — | — |
| `TestAnIgnoredChangeBesideACountedOneSeedsNoUsers` | `internal/links/radius_test.go` | unit | — | — |
| `TestARenameIntoAnotherLanguageIsOneFileGoneAndOneNew` | `internal/links/radius_test.go` | unit | — | — |
| `TestANestedSwiftTargetIsNoPeerOfTheOuterOne` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheProductDenominatorDoesNotDependOnTheImporterRow` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheRootTargetHoldsOnlyWhatNoDeeperTargetHolds` | `internal/links/radius_test.go` | unit | — | — |
| `TestMissingContentOfALanguageLeftOutLeavesTheNumberExact` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheImportersOfTheChangeAreUnfiltered` | `internal/links/radius_test.go` | unit | — | — |
| `TestEachStateOfAChangedFileCarriesItsReason` | `internal/links/radius_test.go` | unit | — | — |
| `TestTheWalkSeedsEachKindOfChangedFile` | `internal/links/radius_test.go` | unit | — | — |
| `TestAChangeOfManyNamesReachesTheUserOfTheLast` | `internal/links/radius_test.go` | unit | — | — |
| `TestImportRuleMarksInEachLanguage` | `internal/links/rules_test.go` | unit | — | — |
| `TestImportRulesCompareWithTheBase` | `internal/links/rules_test.go` | unit | — | — |
| `TestImportRulesSayWhatTheyCannotCheck` | `internal/links/rules_test.go` | unit | — | G-2 |
| `TestImportRuleWordingStandingEvidenceAndReport` | `internal/links/rules_test.go` | unit | — | — |
| `TestImportRulesAreCheckedEachOnItsOwn` | `internal/links/rules_test.go` | unit | — | — |
| `TestLinksWordingStandingAndEvidence` | `internal/links/wording_test.go` | unit | — | — |
| `TestServeEndsWhenItsContextEnds` | `internal/mcpserver/server_test.go` | unit | — | — |
| `TestAQuestionWaitsForAFreeAnswerSlot` | `internal/mcpserver/server_test.go` | unit | — | — |
| `TestAChangedProgramIsNotedInEveryAnswerAndRefusal` | `internal/mcpserver/server_test.go` | unit | — | G-4 |
| `TestSchemaCheckerFindsAMissingMember` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `TestEveryAnswerMatchesTheOutputSchema` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `TestDescriptionsAndSchemasNameNoWorkflowMoment` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `TestReportTakesOptionalListsOfFilesAndPaths` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `TestBaseIsOptionalInEveryTool` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `TestEveryToolIsReadOnlyClosedAndIdempotent` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `FuzzArguments` | `internal/mcpserver/tools_test.go` | unit | — | — |
| `TestDecodeRefusesARecordOutsideItsBounds` | `internal/parse/decode_test.go` | unit | — | — |
| `TestIntegrationGrammarsReachOnlyTheFailingHost` | `internal/parse/modules_integration_test.go` | integration | — | G-8 |
| `TestEmbeddedModulesMatchThePins` | `internal/parse/modules_test.go` | unit | R-8 | — |
| `TestTheCapIsTheLargestNeedOfTheMemoryTable` | `internal/parse/memory_table_test.go` | unit | R-9 | — |
| `TestEachGrammarNeedsWhatTheMemoryTableRecords` | `internal/parse/memory_grammars_test.go` | grammars | R-9 | — |
| `TestNodesAreTheTreeInTextOrder` | `internal/parse/nodes_test.go` | unit | — | — |
| `TestNodesFlagWhatTheGrammarCouldNotRead` | `internal/parse/nodes_test.go` | unit | — | — |
| `TestNodesFlagAMissingToken` | `internal/parse/nodes_test.go` | unit | — | — |
| `TestEveryKindHasOneIndex` | `internal/parse/nodes_test.go` | unit | — | — |
| `TestAWalkReadsWhatReadReadsAndKeepsNoMemory` | `internal/parse/nodes_test.go` | unit | — | — |
| `TestEveryGrammarAnswersAQuery` | `internal/parse/parse_test.go` | unit | — | — |
| `TestReadAppliesPredicates` | `internal/parse/parse_test.go` | unit | — | — |
| `TestReadRefusesWhatItDoesNotKnow` | `internal/parse/parse_test.go` | unit | — | — |
| `TestReadTakesAnyBytes` | `internal/parse/parse_test.go` | unit | — | — |
| `TestADeeplyNestedFileIsReadOrRefused` | `internal/parse/parse_test.go` | unit | — | — |
| `TestAFileOverTheCapIsAnErrorAndTheNextCallWorks` | `internal/parse/parse_test.go` | unit | — | — |
| `TestAFileOverTheRecycleSizeIsReadAndTheNextCallWorks` | `internal/parse/parse_test.go` | unit | — | — |
| `TestReadsFromManyGoroutinesAllSucceed` | `internal/parse/parse_test.go` | unit | — | — |
| `TestOneFileIsReadAtATimeAcrossGrammars` | `internal/parse/parse_test.go` | unit | — | — |
| `TestClosingOneParserLeavesAnotherWorking` | `internal/parse/parse_test.go` | unit | — | — |
| `TestPlanningFileMarks` | `internal/process/process_test.go` | unit | — | — |
| `TestADeclaredPlanningFolderMarksItsFiles` | `internal/process/process_test.go` | unit | — | G-2 |
| `TestAnAddedWorkingNoteNameIsACandidate` | `internal/process/process_test.go` | unit | — | — |
| `TestDocChurnMark` | `internal/process/process_test.go` | unit | — | — |
| `TestProcessRunsWithoutALanguageEntry` | `internal/process/process_test.go` | unit | — | — |
| `TestProcessWordingStandingAndEvidence` | `internal/process/process_test.go` | unit | — | — |
| `TestAChangeToTheRepositorysOwnFileIsMarked` | `internal/process/process_test.go` | unit | — | G-2 |
| `TestALooseningDeclarationStaysAMarkNamingWhatItLoosens` | `internal/process/process_test.go` | unit | — | G-2 |
| `TestADeclarationThatOnlyTightensIsALineNotAMark` | `internal/process/process_test.go` | unit | — | — |
| `TestTheProcessRulesThatRan` | `internal/process/process_test.go` | unit | — | — |
| `TestDefinedTwiceCountsLinesThatAreNotCommentedOut` | `internal/settings/settings_test.go` | unit | — | — |
| `TestComposeOnlyMarks` | `internal/settings/settings_test.go` | unit | — | — |
| `TestBrokenSettingsFileStopsTheAudit` | `internal/settings/settings_test.go` | unit | — | — |
| `TestNoSettingsFileStopsTheAudit` | `internal/settings/settings_test.go` | unit | — | — |
| `TestDefinedTwiceRunsOnAReadSettingsFileOnly` | `internal/settings/settings_test.go` | unit | — | — |
| `TestSettingsWordingStandingAndEvidence` | `internal/settings/wording_test.go` | unit | — | G-2 |
| `TestExplainGivesTheEvidenceOfEachRule` | `internal/shape/explain_test.go` | unit | — | — |
| `TestExplainHoldsNoFileContentOrSettingValue` | `internal/shape/explain_test.go` | unit | — | G-2 |
| `TestExplainGivesTheEvidenceOfAFunctionNestedDeeper` | `internal/shape/explain_test.go` | unit | — | — |
| `TestAnExplainAnswerStatesTheCountingRuleOnce` | `internal/shape/explain_test.go` | unit | — | — |
| `TestDetectMarksFunctionsAChangeMadeComplexOrDeeper` | `internal/shape/functions_test.go` | unit | — | — |
| `TestDetectMarksATestCopiedFromTwoOthers` | `internal/shape/copies_test.go` | unit | — | — |
| `TestDetectSaysWhichTestFilesItDidNotCompare` | `internal/shape/copies_test.go` | unit | — | — |
| `TestDetectOnEachLanguageSample` | `internal/shape/shape_test.go` | unit | — | — |
| `TestRatioMarks` | `internal/shape/shape_test.go` | unit | — | — |
| `TestFileSizeMarks` | `internal/shape/shape_test.go` | unit | — | — |
| `TestAdditionMarks` | `internal/shape/shape_test.go` | unit | — | — |
| `TestFolderSizeMarks` | `internal/shape/folders_test.go` | unit | — | — |
| `TestARepositorysOwnFolderLimitApplies` | `internal/shape/folders_test.go` | unit | — | — |
| `TestAFolderWithContentPlimsollLacksGetsNoFolderSizeItem` | `internal/shape/folders_test.go` | unit | — | — |
| `TestFolderRowsShowAFolderWithItsSubfolders` | `internal/shape/folders_test.go` | unit | — | G-5 |
| `TestFolderGrowthMarks` | `internal/shape/folder_growth_test.go` | unit | — | — |
| `TestWhatGrowthCouldNotBeMeasuredForIsSaid` | `internal/shape/folder_growth_test.go` | unit | — | — |
| `TestARepositorysOwnLineLimitAppliesToEveryFile` | `internal/shape/shape_test.go` | unit | — | — |
| `TestSplitShowsWhenTheRatioIsOverItsLimit` | `internal/shape/shape_test.go` | unit | — | — |
| `TestUnchangedOverLimitsGivesOnlyStanding` | `internal/shape/shape_test.go` | unit | — | — |
| `TestChurnCoversTheLast150Commits` | `internal/shape/shape_test.go` | unit | — | — |
| `TestTestCodeInsideProductFilesCountsAsTestLines` | `internal/shape/shape_test.go` | unit | — | — |
| `TestShapeNamesTheDecidingRulesThatRan` | `internal/shape/shape_test.go` | unit | — | — |
| `TestALockfileMatchedByTextIsNamed` | `internal/shape/shape_test.go` | unit | — | — |
| `TestDeclaredTestKindsGetRowsThatAddUpToTheTestLines` | `internal/shape/shape_test.go` | unit | — | — |
| `TestWordingOfEachRuleAndChange` | `internal/shape/wording_test.go` | unit | — | — |
| `TestStandingNamesTheRatioAndCountsFilesPerLimit` | `internal/shape/wording_test.go` | unit | — | — |
| `TestBuildListsWhatAChangeDeclaredInEachLanguage` | `internal/snapshot/additions_test.go` | unit | — | — |
| `TestBuildSaysWhereAnAddedNameIsUsed` | `internal/snapshot/additions_test.go` | unit | — | — |
| `TestBuildLeavesOutWhatAFrameworkLoadsAndWhatALibraryExports` | `internal/snapshot/additions_test.go` | unit | — | — |
| `TestBuildListsNamesakesAndNamesOfAnyScript` | `internal/snapshot/additions_test.go` | unit | — | — |
| `FuzzBuildReadsAnySourceFile` | `internal/snapshot/additions_test.go` | unit | — | — |
| `TestBuildAnswersAChangeOfManyCopiedFunctions` | `internal/snapshot/bounded_test.go` | unit | — | — |
| `TestBuildAnswersATestsTableOfManyPatternsThatMatchNothing` | `internal/snapshot/bounded_test.go` | unit | — | — |
| `TestBuildClassifiesEachSampleLanguage` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildLeavesOutWhatIsNotCode` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildNamesExtensionsWithoutAnEntry` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildCountsLinesOfAwkwardContent` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildCopiesAnUnchangedFileFromNow` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestEveryLanguageEntryHasItsSample` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildLeavesOutGeneratedFiles` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildListsPlanningAndReviewFiles` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildListsAddedWorkingNoteNames` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildFlagsCodeFilesUnderRecordPaths` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildCountsTestCodeInsideProductFiles` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildGivesASharedSuffixToTheEntryWithMoreFilesOfItsOwn` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildListsAFileTheParserCannotRead` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestBuildMeasuresEachDeclaredTestKind` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestQuestionsWithOppositeKindOrdersKeepTheirOwnKinds` | `internal/snapshot/build_test.go` | unit | — | — |
| `TestCompareLinesFindsWhatWasAddedAndRemoved` | `internal/snapshot/compare_internal_test.go` | unit | — | — |
| `TestAlikeIsTwiceTheSharedLinesOverAll` | `internal/snapshot/compare_internal_test.go` | unit | — | — |
| `TestBuildReadsSettingNamesNeverValues` | `internal/snapshot/facts_test.go` | unit | — | G-2 |
| `TestBuildReadsRuntimeDependencies` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestBuildNamesDependenciesNoLockfileHolds` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestBuildLeavesAnUnreadableManifestOut` | `internal/snapshot/facts_test.go` | unit | — | G-2 |
| `TestBuildSumsTheFootprintByArea` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestBuildFlagsUsableCommits` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestBuildGivesEachHistoryPathItsArea` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestWantsNamesWhatTheReaderReads` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestTouchesCountUsableCommitsPerPath` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestWantsOfReadsRootLicenceFiles` | `internal/snapshot/facts_test.go` | unit | — | — |
| `TestBuildListsFunctionsAChangeMadeComplexOrDeeper` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildMeasuresFunctionsInEveryLanguage` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildListsAFunctionThatRepeatsABlock` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildListsATestCopiedFromTwoOthersInEveryLanguage` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildDoesNotListATestThatGainsACase` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildListsACopiedTestFromTwentyLines` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildNamesTheFirstOfTestsAddedTogether` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildReadsARenamedTestFileAtItsOldPath` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildDoesNotCompareATestFileWithoutItsBase` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildBoundsTheTestFilesAndComparisonsItReads` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildDoesNotReadCOrCatchTests` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildReadsASignedNumberAsOneValue` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildComparesTestsFromTheFloorsOfTokensAndStatements` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildDoesNotCompareATestWithTheTestInsideIt` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildListsATestAddedAboveItsLookalikesAndNoTestUnlikeThem` | `internal/snapshot/copied_tests_test.go` | unit | — | — |
| `TestBuildMeasuresOnlyProductCodeItCanRead` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildCountsFunctionsItCannotMeasure` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildLeavesOutCodeTheChangeDidNotWrite` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildLeavesOutFilesFromAnotherProject` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildLeavesOutCopiesOfCodeAtTheBase` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildKeepsNoFunctionText` | `internal/snapshot/functions_test.go` | unit | — | G-2 |
| `TestBuildMeasuresNestedFunctionsInTimeThatGrowsWithTheFile` | `internal/snapshot/functions_test.go` | unit | — | — |
| `TestBuildReadsWhatAProjectDeclares` | `internal/snapshot/layout_test.go` | unit | — | G-2 |
| `TestBuildCountsADeclaredTestFolderAsTestCode` | `internal/snapshot/layout_test.go` | unit | — | — |
| `TestBuildReadsTheLimitsARepositorySets` | `internal/snapshot/limits_test.go` | unit | — | G-2 |
| `TestLineTextKeepsALastLineWithoutANewline` | `internal/snapshot/lines_internal_test.go` | unit | — | — |
| `TestBuildMarksTheImportsAChangeWrote` | `internal/snapshot/links_added_test.go` | unit | — | — |
| `TestBuildAddsNoImportWhoseBaseContentIsMissing` | `internal/snapshot/links_added_test.go` | unit | — | — |
| `TestBuildFollowsImportsIntoDartWorkspaceMembers` | `internal/snapshot/links_dart_test.go` | unit | — | — |
| `TestBuildFollowsGoImportsAcrossModules` | `internal/snapshot/links_go_test.go` | unit | — | — |
| `TestBuildListsRustFilesThatOnlyPassImportsOn` | `internal/snapshot/links_rust_test.go` | unit | — | — |
| `TestBuildFollowsRustImportsToFiles` | `internal/snapshot/links_rust_test.go` | unit | — | — |
| `TestBuildFollowsRustCratesAndModules` | `internal/snapshot/links_rust_test.go` | unit | — | — |
| `TestBuildReadsATargetDependencyOfTwoPlatformsAsAmbiguous` | `internal/snapshot/links_rust_test.go` | unit | — | G-4 |
| `TestQuestionsAtTheSameTimeShareRustReadings` | `internal/snapshot/links_rust_test.go` | unit | — | — |
| `TestBuildSortsTypeScriptImportsIntoKinds` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildResolvesAliasesFromTheRootConfig` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildListsFilesThatOnlyPassImportsOn` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildCountsTypeScriptImportsBuiltAtRunTime` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildLinksTheSameContentUnderTwoSuffixes` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildMarksImportsUnderTypeChecking` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildCountsPythonImportsBuiltAtRunTime` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildListsPythonFilesThatOnlyPassImportsOn` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildListsDartFilesThatOnlyPassImportsOn` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildFollowsGoImportsToFolders` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildCountsEachLanguageApart` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildResolvesEachSideAgainstItsOwnFiles` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildKeepsNoImportText` | `internal/snapshot/links_test.go` | unit | — | G-2 |
| `TestBuildFollowsDartImportsToFiles` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildFollowsJavaAndKotlinImportsToPackages` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildFollowsPythonImportsToFiles` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildFollowsCSharpUsingsToNamespaces` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildFollowsSwiftImportsToModules` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildFollowsIncludesToFiles` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildReadsImportsAroundASyntaxError` | `internal/snapshot/links_test.go` | unit | — | — |
| `TestBuildNarrowsJavaImportsByModuleAndName` | `internal/snapshot/links_test.go` | unit | — | — |
| `FuzzBuildFollowsImportsUnderAnyPrefixFile` | `internal/snapshot/prefix_test.go` | unit | — | — |
| `TestBuildFollowsTypeScriptConfigsAndWorkspacePackages` | `internal/snapshot/links_typescript_test.go` | unit | — | — |
| `FuzzBuildReadsAnyLockfile` | `internal/snapshot/lockfiles_test.go` | unit | — | — |
| `FuzzBuildReadsAnyManifest` | `internal/snapshot/lockfiles_test.go` | unit | — | G-2 |
| `TestWithBlankedKeepsCleanFunctionsAndLosesNone` | `internal/snapshot/macros_internal_test.go` | unit | — | — |
| `TestRewriteMacrosKeepsOffsetsAndRewritesWholeNames` | `internal/snapshot/macros_internal_test.go` | unit | — | — |
| `TestRewriteMacrosTakesTimeThatGrowsWithTheFile` | `internal/snapshot/macros_internal_test.go` | unit | — | — |
| `TestBuildReadsTheTextKeysOfTheOwnFile` | `internal/snapshot/ownfile_test.go` | unit | — | G-2 |
| `TestDeclaredValuesSayWhatLoosens` | `internal/snapshot/ownfile_test.go` | unit | — | — |
| `TestAShebangScriptIsCodeOfItsLanguage` | `internal/snapshot/scripts_test.go` | unit | — | — |
| `TestAScriptIsAUseOfAnAddedName` | `internal/snapshot/scripts_test.go` | unit | — | — |
| `TestTheOwnFileIgnoresFoldersAndFiles` | `internal/snapshot/ownfile_test.go` | unit | — | — |
| `TestBuildReadsTheAcknowledgedTableOfTheOwnFile` | `internal/snapshot/ownfile_test.go` | unit | — | G-2 |
| `TestBuildReadsTheImportRulesOfTheOwnFile` | `internal/snapshot/ownfile_test.go` | unit | — | G-2 |
| `TestBuildReadsTheTestsTableOfTheOwnFile` | `internal/snapshot/ownfile_test.go` | unit | — | G-2 |
| `TestBuildReadsTheBannedTableOfTheOwnFile` | `internal/snapshot/banned_test.go` | unit | — | G-2 |
| `TestTheBannedTableIsComparedByNameAndCanonicalText` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestBuildCountsBannedOccurrencesOnBothSides` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestWantsSelectOnlyTheFilesAnEntrySelects` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestBannedReachesSelectedPlainFilesAndSkipsUnknownContent` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestATableNamingTooManyPathPatternsIsNotApplied` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestATableTooLargeToCompileIsNotApplied` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestEntriesSharingATextShareItsLines` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestWhatMarksHoldStaysWithinTheTablesMemory` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestAKeptFileServesOnlyItsPathAndTheTableThatReachesIt` | `internal/snapshot/banned_test.go` | unit | — | G-4 |
| `TestTheBudgetDecidesTheSameInAnyOrderOfFiles` | `internal/snapshot/banned_test.go` | unit | — | G-4 |
| `TestFilesNoEntryReachesAreNotCharged` | `internal/snapshot/banned_test.go` | unit | — | G-4 |
| `TestAnEntryNamingMorePathPatternsIsChargedMoreVisits` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestAnEntryTooCostlyForTheQuestionIsNamedNotMatched` | `internal/snapshot/banned_test.go` | unit | — | — |
| `FuzzBuildReadsAnyBannedTable` | `internal/snapshot/banned_test.go` | unit | — | — |
| `TestCompiledSizeIsNeverBelowTheBuiltProgram` | `internal/snapshot/bancost_internal_test.go` | unit | — | — |
| `TestTheSearchGivesEveryLineAMatchIsOn` | `internal/snapshot/bansearch_internal_test.go` | unit | — | — |
| `TestTheSearchesStopSoonAfterTheirWork` | `internal/snapshot/bansearch_internal_test.go` | unit | — | — |
| `TestAnAddedOccurrenceIsMarkedInEveryLanguage` | `internal/banned/banned_test.go` | unit | — | — |
| `TestStandingGrownAndResolvedBans` | `internal/banned/banned_test.go` | unit | — | — |
| `TestBuiltPatternsHoldNoMoreThanTheirCharge` | `internal/snapshot/bancost_internal_test.go` | unit | — | — |
| `TestTheTestsTableReadsBackWhatWasWritten` | `internal/snapshot/ownfile_test.go` | unit | — | — |
| `FuzzTheOwnFile` | `internal/snapshot/ownfile_test.go` | unit | — | G-2 |
| `FuzzBuildReadsAnyOwnFile` | `internal/snapshot/ownfile_toml_test.go` | unit | — | G-2 |
| `FuzzBuildReadsAnyPytestINI` | `internal/snapshot/ownfile_toml_test.go` | unit | — | — |
| `TestBuildReadsADeeplyNestedOwnFile` | `internal/snapshot/ownfile_toml_test.go` | unit | — | — |
| `TestTheOwnFileReadsTheSameInEveryTOMLSpelling` | `internal/snapshot/ownfile_toml_test.go` | unit | — | — |
| `TestTheOwnFileTakesWidenedValuesThatNameTrackedPaths` | `internal/snapshot/ownfile_toml_test.go` | unit | — | G-2 |
| `TestAReadingTheParserCouldNotStartIsNotKept` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `TestACountOfCodeLinesParsesNoFileThatIsParsedAlready` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `TestAFullCacheDropsOnlyReadingsNoLaterQuestionUsed` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `TestReadingsOverTheBoundStayForTheirQuestionAndGoWhenALaterOneEnds` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `TestAQuestionOverTheBoundKeepsTheOlderReadingsItUsesAfterNewContent` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `TestPrintsAreKeptPerGrammar` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `TestWhatAnUnfinishedReadingGaveIsNotKept` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `FuzzKeptReadingsEqualFreshOnes` | `internal/snapshot/readings_internal_test.go` | unit | — | — |
| `TestBuildCountsTheCodeLinesOfAFile` | `internal/snapshot/folders_test.go` | unit | — | — |
| `TestAKeptCountOfCodeLinesBelongsToItsLanguage` | `internal/snapshot/folders_test.go` | unit | — | G-4 |
| `TestAKeptCountOfCodeLinesIsTheSameForAChangedFile` | `internal/snapshot/folders_test.go` | unit | — | G-4 |
| `TestBuildCountsTheEarlierSizeByTheSameRules` | `internal/snapshot/folders_test.go` | unit | — | — |
| `TestAFolderOfGoProgramCodeAloneIsComposition` | `internal/snapshot/folders_test.go` | unit | — | — |
| `TestKeptReadingsEqualFreshOnes` | `internal/snapshot/readings_test.go` | unit | — | G-4 |
| `TestTouchesFollowRenamesAlongTheGraph` | `internal/snapshot/renames_test.go` | unit | — | — |
| `TestARunPastedTwiceIsOneRepeat` | `internal/snapshot/repeats_internal_test.go` | unit | — | — |
| `TestBuildKeepsCommentedOutNamesApart` | `internal/snapshot/settings_test.go` | unit | — | — |
| `TestBuildReadsComposeEnvironmentKeys` | `internal/snapshot/settings_test.go` | unit | — | G-2 |
| `FuzzBuildReadsAnySettingsTemplate` | `internal/snapshot/settings_test.go` | unit | — | G-2 |
| `FuzzBuildReadsAnyComposeFile` | `internal/snapshot/settings_test.go` | unit | — | G-2 |
| `TestStringsAreLiteralPiecesAndTheirHolesCode` | `internal/snapshot/strings_internal_test.go` | unit | — | — |
| `TestDeeplyNestedHolesAreRead` | `internal/snapshot/strings_internal_test.go` | unit | — | — |
| `FuzzEachToken` | `internal/snapshot/strings_internal_test.go` | unit | — | — |
| `TestCommentsEndWhereTheirLanguageEndsThem` | `internal/snapshot/strings_internal_test.go` | unit | — | — |
| `TestMaskedBlanksCommentsFillsMultilineStringsAndKeepsStrings` | `internal/snapshot/strings_internal_test.go` | unit | — | — |
| `TestGlobMatchesTriesNoFailedPositionAgain` | `internal/snapshot/tsconfig_internal_test.go` | unit | — | — |
| `TestUnitsAreTheDeclarationsOfAFileWithTheNamesTheyDeclareDirectly` | `internal/snapshot/units_internal_test.go` | unit | — | — |
| `TestAnAttributeBeforeAUnitIsPartOfIt` | `internal/snapshot/units_internal_test.go` | unit | — | — |
| `govulncheck` | `Makefile` | scan | — | — |

## Kept

| Id | Levels | Reason |
|---|---|---|
| G-2 | unit, integration | the unit tests build snapshots from files in memory; only the integration test sees the reader ask real git for the content of a binary file or one plimsoll does not need |
| G-4 | unit, integration, e2e | the unit tests compare kept and fresh readings in one process; only real git shows a kept history drifting from a fresh read after a rebase, an amend, a deepened or partial clone or another `GIT_DIR`; only the running program sees its own program file renamed away and replaced (its exception) |
| G-5 | unit, integration | the unit tests order marks and sections in `internal/answer`; the integration test sees the report's sections in the detector list's order through the real server and its JSON |
| G-7 | unit, integration | the guard sees imported packages only; the integration test sees git itself reaching a remote, which no import shows |
| R-9 | unit, grammars | the unit test reads only the committed table, offline on every run; only the grammars test parses each row's file again under the rebuilt modules, which catches a grammar or pin change that needs more than the table records |

## Rules

The repository's own rules that its tests check. They are not the requirement ids (`R-01`…) of the local requirements
file.

- **R-1**: dependencies beyond the standard library are only the MCP Go SDK in `internal/mcpserver`, wazero in
  `internal/parse` and go-toml in `internal/snapshot`.
- **R-2**: no package imports a network package, tests included.
- **R-3**: only `internal/gitrepo` runs a program.
- **R-4**: the import directions hold: a detector imports only `internal/answer` and `internal/snapshot`, and
  `internal/parse` imports nothing of this module.
- **R-5**: `THIRD_PARTY_NOTICES.md` names every redistributed module and grammar source with its licence.
- **R-6**: `docs/agent-setup.md` carries the README's install and connect commands.
- **R-7**: `docs/rules.md` and `docs/agent-setup.md` name every mark the code gives and no other.
- **R-8**: the embedded grammar modules are the ones `internal/parse/grammars/pins.txt` records.
- **R-9**: the parser's memory cap is the largest need recorded in `internal/parse/grammars/memory.txt`, and each
  recorded file needs exactly its pages at the pins.
- **R-10**: every gosec exception, a rule in `.golangci.yml` or a `nolint` comment, carries an entry with an ID, a
  reason and an expiry, and no other form silences gosec.
