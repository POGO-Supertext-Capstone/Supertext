// Copyright (C) 2026 Jacob Hampton, Jamie Murphy, Tom Sharp, Lukas Werner
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

const items = document.querySelectorAll('.slide-preview');
const mainSlide = document.querySelector('.slide-holder');
const slideNumber = document.getElementById('slide-number');
const showName = document.getElementById('show-name').textContent;

const totalSlides = items.length;

slideNumber.min = 1;
slideNumber.max = totalSlides;

// selectes a slide a grabs the edit template for the main slide viewer
function selectSlide(num) {
  if (num < 1 || num > totalSlides) return;

  const selected = items[num - 1];

  items.forEach(el => el.classList.remove('active'));
  selected.classList.add('active');

  // fallback
  mainSlide.innerHTML = selected.querySelector('.content').innerHTML;
  mainSlide.id = selected.id;

  fetch(`/v2/show/${showName}/${selected.id}/edit`)
  .then((response) => {
    if (!response.ok) {
      throw new Error(`HTTP error! Status: ${response.status}`);
    }
    return response.text();
  })
  .then((html) => {
    mainSlide.innerHTML = html;
    htmx.process(mainSlide); // hx-put will not work without this
  })
  .catch((error) => {
    console.error('Fetch error:', error);
  });
  
  slideNumber.value = num;

  selected.scrollIntoView({
    behavior: 'smooth',
    block: 'nearest'
  });
}

// updates the preview of the slide once PUT request is made
function handlePreviewUpdate(slideId) {
  console.log("TEST");

  const preview = document.getElementById(slideId);
  console.log(slideId);
  if (!preview) return;

  const updatedContent = mainSlide.querySelector('.content');
  if (!updatedContent) return;

  // Update sidebar preview
  preview.querySelector('.content').innerHTML = updatedContent.innerHTML;
}

// ensures paragraph doesn't include illegal characters / tags
function ensureParagraph(element) {
  element.querySelectorAll('br').forEach(br => br.remove());

  if (!element.textContent.trim()) {
    element.innerHTML = '<p></p>';
    return;
  }
}

// prevents illegal tags from being entered, and stops 
// user from being able to break out of <p></p>
document.addEventListener('keydown', function(e) {
  if (!e.target.matches('[contenteditable="true"]')) return;
  
  const editor = e.target;
  // if innter html is <p></p>, move cursor into <p>
  if (editor.innerHTML.trim() === '<p></p>') {
    const p = editor.querySelector('p');
    const range = document.createRange();

    range.selectNodeContents(p);
    range.collapse(true);

    const selection = window.getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
  }

  // prevent <br> from being added
  if (e.key === 'Enter') {
    e.preventDefault();
    document.execCommand('insertParagraph');
  }
});


// allow selecting of slides
items.forEach((item, index) => {
  item.addEventListener('click', () => {
    selectSlide(index + 1);
  });
});

// allow for slide number to be changed
slideNumber.addEventListener('change', () => {
  let value = Number(slideNumber.value);
  if (!Number.isInteger(value)) {
    value = 1;
  }
  value = Math.max(1, Math.min(value, totalSlides));
  selectSlide(value);
  slideNumber.blur();
});

if (totalSlides > 0) {
  selectSlide(1);
}