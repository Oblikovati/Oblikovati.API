// SPDX-License-Identifier: Apache-2.0
//! Validation of the point keys of a plot series.

impl crate::wire::PlotSeriesSpec {
    /// Refuses a number of keys that is different from the number of points, because the host
    /// could not tell which key a point has.
    ///
    /// ```
    /// let series = oblikovati_api::wire::PlotSeriesSpec {
    ///     x: Some(vec![1.0, 2.0]),
    ///     keys: Some(vec!["a".into()]),
    ///     ..Default::default()
    /// };
    /// assert!(series.validate().is_err());
    /// ```
    pub fn validate(&self) -> Result<(), crate::Error> {
        let keys = self.keys.as_ref().map_or(0, Vec::len);
        let points = self.x.as_ref().map_or(0, Vec::len);
        if keys == 0 || keys == points {
            return Ok(());
        }
        Err(crate::Error(format!(
            "plot series {:?}: got {keys} keys for {points} points, expected no keys or one key for each point",
            self.id
        )))
    }
}
