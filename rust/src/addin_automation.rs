// SPDX-License-Identifier: Apache-2.0
//! The description of an add-in's automation methods: the typed call and the validation.

use crate::{
    Error,
    client::{AddIns, Caller},
    types::{
        AUTOMATION_ADDITIVE, AUTOMATION_DESTRUCTIVE, AUTOMATION_EFFECT_UNSPECIFIED,
        AUTOMATION_READ_ONLY, AutomationEffect,
    },
    wire::{
        AUTOMATION_DESCRIBE, AutomationDescription, AutomationMethodInfo, CallAddInAutomationArgs,
    },
};
use std::collections::BTreeSet;

impl<T: Caller> AddIns<'_, T> {
    /// Returns the automation methods that an add-in offers, for `call_automation`. It fails for
    /// an add-in that has no `automation.describe`. The add-in made the reply, so check each
    /// method with `validate` before you use it.
    /// Example: `client.add_ins().describe_automation("com.example.solver")?`.
    pub fn describe_automation(&self, id: &str) -> Result<AutomationDescription, Error> {
        let reply = self.call_automation(&CallAddInAutomationArgs {
            id: id.into(),
            method: AUTOMATION_DESCRIBE.into(),
            ..Default::default()
        })?;
        let described = reply.result.0.clone();
        described
            .and_then(|value| serde_json::from_value::<AutomationDescription>(value).ok())
            .filter(|description| description.methods.is_some())
            .ok_or_else(|| {
                Error(format!(
                    "add-in {id:?}: {AUTOMATION_DESCRIBE} replied {:?}, expected an object with a list of methods",
                    reply.result.0
                ))
            })
    }
}

impl AutomationEffect {
    /// Reports whether this is a declared effect or unspecified.
    ///
    /// ```
    /// assert!(oblikovati_api::types::AUTOMATION_READ_ONLY.is_valid());
    /// ```
    pub fn is_valid(&self) -> bool {
        [
            AUTOMATION_EFFECT_UNSPECIFIED,
            AUTOMATION_READ_ONLY,
            AUTOMATION_ADDITIVE,
            AUTOMATION_DESTRUCTIVE,
        ]
        .contains(self)
    }
}

impl AutomationDescription {
    /// Refuses a description with an invalid method or with two methods of the same name. Use it
    /// in the tests of an add-in. A client that must keep the good methods checks each one instead.
    ///
    /// ```
    /// use oblikovati_api::wire::AutomationDescription;
    /// assert!(AutomationDescription::default().validate().is_ok());
    /// ```
    pub fn validate(&self) -> Result<(), Error> {
        let mut seen = BTreeSet::new();
        for method in self.methods.iter().flatten() {
            method.validate()?;
            if !seen.insert(&method.name) {
                return Err(Error(format!(
                    "automation method {:?}: got it two times, expected one description for each name",
                    method.name
                )));
            }
        }
        Ok(())
    }
}

impl AutomationMethodInfo {
    /// Refuses a method without a name or a summary, the reserved name, a schema that is not for a
    /// JSON object, and an unknown effect.
    ///
    /// ```
    /// let method = oblikovati_api::wire::AutomationMethodInfo {
    ///     name: "calc.add".into(),
    ///     summary: "Adds two numbers.".into(),
    ///     ..Default::default()
    /// };
    /// assert!(method.validate().is_ok());
    /// ```
    pub fn validate(&self) -> Result<(), Error> {
        match self.problem() {
            None => Ok(()),
            Some(problem) => Err(Error(format!(
                "automation method {:?}: {problem}",
                self.name
            ))),
        }
    }

    fn problem(&self) -> Option<String> {
        if self.name.trim().is_empty() {
            return Some("expected a name that is not empty".into());
        }
        if self.name == AUTOMATION_DESCRIBE {
            return Some("expected a name that is not reserved".into());
        }
        if self.summary.trim().is_empty() {
            let summary = &self.summary;
            return Some(format!(
                "got the summary {summary:?}, expected a text that is not empty"
            ));
        }
        if !self.effect.is_valid() {
            let effect = &self.effect.0;
            return Some(format!(
                "got the effect {effect:?}, expected readOnly, additive, destructive, or no effect"
            ));
        }
        let schema = self.schema.0.as_ref()?;
        (schema["type"] != "object").then(|| {
            format!("got the schema {schema}, expected a JSON Schema with the type \"object\"")
        })
    }
}
