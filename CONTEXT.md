# Passe-partout

Passe-partout lets an agent request the use of a secret without learning its value.

## Language

**Secret reference**:
A human-readable locator that identifies a secret by provider metadata, such as its project, environment, and key name. It never contains the secret value, even in encoded form.

**Secret value**:
Confidential data held in a vault that the user wants to use without disclosing it to the model.

**Default search scope**:
The location the user selects when configuring a provider in `pp`. For Proton Pass it is a vault; for SecretOps it is a project and environment.
