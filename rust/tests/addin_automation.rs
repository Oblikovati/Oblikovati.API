// SPDX-License-Identifier: Apache-2.0
//! The description of the automation methods, from the add-in and from the client side.
use oblikovati_api::{
    Error,
    client::{Caller, Client},
    json::JsonValue,
    types::{AUTOMATION_READ_ONLY, AutomationEffect},
    wire::{
        AUTOMATION_DESCRIBE, AutomationDescription, AutomationMethodInfo,
        METHOD_ADD_INS_CALL_AUTOMATION,
    },
};
use serde_json::{Value, json};

struct DescribedAddIn {
    reply: &'static str,
}

impl Caller for DescribedAddIn {
    fn call(&self, method: &str, request: &[u8]) -> Result<Vec<u8>, Error> {
        assert_eq!(method, METHOD_ADD_INS_CALL_AUTOMATION);
        let sent: Value = serde_json::from_slice(request).unwrap();
        assert_eq!(
            sent,
            json!({"id": "com.x.calc", "method": "automation.describe"})
        );
        Ok(self.reply.as_bytes().to_vec())
    }
}

fn described(reply: &'static str) -> Result<AutomationDescription, Error> {
    Client::new(DescribedAddIn { reply })
        .add_ins()
        .describe_automation("com.x.calc")
}

fn add() -> AutomationMethodInfo {
    AutomationMethodInfo {
        name: "calc.add".into(),
        summary: "Adds two numbers.".into(),
        schema: JsonValue(Some(json!({"type": "object"}))),
        effect: AUTOMATION_READ_ONLY,
    }
}

fn refusal(method: AutomationMethodInfo) -> String {
    method.validate().unwrap_err().0
}

#[test]
fn the_client_reads_the_description_of_an_add_in() {
    let reply = r#"{"result":{"methods":[{"name":"calc.add","summary":"Adds two numbers.","schema":{"type":"object"},"effect":"readOnly"}]}}"#;
    let methods = described(reply).unwrap().methods.unwrap();
    assert_eq!(methods, [add()]);
}

#[test]
fn an_empty_list_of_methods_is_a_description() {
    let description = described(r#"{"result":{"methods":[]}}"#).unwrap();
    assert_eq!(description.methods, Some(Vec::new()));
}

#[test]
fn a_reply_without_a_description_names_the_add_in() {
    for reply in [
        r#"{"result":["calc.add"]}"#,
        r#"{"result":null}"#,
        r#"{"result":{"calls":[]}}"#,
        "{}",
    ] {
        let failure = described(reply).unwrap_err().0;
        assert!(failure.contains("com.x.calc"), "{failure}");
    }
}

#[test]
fn a_correct_method_is_valid_with_and_without_a_schema() {
    assert!(add().validate().is_ok());
    let mut bare = add();
    bare.schema = JsonValue::default();
    bare.effect = AutomationEffect::default();
    assert!(bare.validate().is_ok());
}

#[test]
fn a_bad_method_is_refused_with_the_problem() {
    let named = |name: &str| AutomationMethodInfo {
        name: name.into(),
        ..add()
    };
    assert!(refusal(named(" ")).contains("name"));
    assert!(refusal(named(AUTOMATION_DESCRIBE)).contains("reserved"));
    let silent = AutomationMethodInfo {
        summary: String::new(),
        ..add()
    };
    assert!(refusal(silent).contains("summary"));
    let explosive = AutomationMethodInfo {
        effect: AutomationEffect("explodes".into()),
        ..add()
    };
    assert!(refusal(explosive).contains("\"explodes\""));
    for schema in [json!([]), json!({"type": "array"}), json!(null)] {
        let method = AutomationMethodInfo {
            schema: JsonValue(Some(schema)),
            ..add()
        };
        assert!(refusal(method).contains("schema"));
    }
}

#[test]
fn a_description_refuses_a_bad_or_repeated_method() {
    let describe = |methods: Vec<AutomationMethodInfo>| {
        AutomationDescription {
            methods: Some(methods),
        }
        .validate()
    };
    assert!(AutomationDescription::default().validate().is_ok());
    assert!(describe(vec![add()]).is_ok());
    assert!(
        describe(vec![add(), add()])
            .unwrap_err()
            .0
            .contains("calc.add")
    );
    assert!(describe(vec![AutomationMethodInfo::default()]).is_err());
}
