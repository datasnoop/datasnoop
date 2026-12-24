# Spec Delta

## ADDED Requirements

### Requirement: Lounge carries the brand
The Lounge SHALL show the DataSnoop wordmark in the version that matches the active theme and SHALL offer the DataSnoop icons to the browser.

#### Scenario: Header in either theme
- **WHEN** the Lounge is shown in Dark or Light
- **THEN** the header shows the white or black wordmark respectively, at 100 px wide or more, with the required clear space

#### Scenario: Browser tab
- **WHEN** the Lounge is loaded
- **THEN** the tab shows the DataSnoop favicon

### Requirement: Typefaces served by the Lounge
The Lounge SHALL serve its interface and monospace typefaces from its own origin.

#### Scenario: No internet access
- **WHEN** the Lounge is used on a network without internet access
- **THEN** text renders in the specified typefaces and no font is requested from another host
