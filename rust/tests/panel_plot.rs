// SPDX-License-Identifier: Apache-2.0
//! The host uses this check before it accepts the point keys of a plot series.
use oblikovati_api::wire::PlotSeriesSpec;

fn series(keys: &[&str]) -> PlotSeriesSpec {
    PlotSeriesSpec {
        id: "designs".into(),
        x: Some(vec![1.0, 2.0]),
        y: Some(vec![3.0, 4.0]),
        keys: Some(keys.iter().map(|key| (*key).to_owned()).collect()),
        ..Default::default()
    }
}

#[test]
fn no_keys_or_one_key_for_each_point_is_valid() {
    assert!(PlotSeriesSpec::default().validate().is_ok());
    assert!(series(&[]).validate().is_ok());
    assert!(series(&["d1", "d2"]).validate().is_ok());
}

#[test]
fn a_different_number_of_keys_is_refused() {
    for keys in [&["d1"][..], &["d1", "d2", "d3"]] {
        let refusal = series(keys).validate().unwrap_err().0;
        assert!(refusal.contains("\"designs\""), "{refusal}");
        assert!(refusal.contains("2 points"), "{refusal}");
    }
}
